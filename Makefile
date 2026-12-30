# Favolotto: single entry point for build, run, test and deploy.
# The web interface (web/) is built with npm and embedded in the binary.
#
#   make                       cross compile for the Raspberry Pi (bin/favolotto)
#   make NFC="pn532 serial"    choose the NFC drivers to compile in
#   make native                build for this machine
#   make run                   run in development mode
#   make web-dev               frontend dev server with hot reload (API on :3000)
#   make fake-serial           fake serial NFC reader for `make run`
#   make install               build the Debian package bin/favolotto_<version>_<arch>.deb
#   make deploy RPI=pi@host    build the package, copy it to the Rpi and install it
#
# Run `make help` for all the targets.

BINARY   := favolotto
SRC      := ./cmd/favolotto
BUILD_DIR := bin
OUT      := $(BUILD_DIR)/$(BINARY)

# NFC drivers to compile in: pn532 and/or serial
NFC ?= serial

# Raspberry Pi target. Zero W / Zero 2 W with 32 bit OS: arm + GOARM=6.
# Use GOARCH=arm64 for a 64 bit OS.
GOOS   ?= linux
GOARCH ?= arm
GOARM  ?= 6

# Development config, for `make run`
CONFIG ?= config.example.json

# NO_WEB=1 skips the frontend build (e.g. on the Rpi, without node): the
# binary embeds whatever is in web/dist.
NO_WEB ?=

# Deploy: ssh destination of the Rpi
RPI ?= pi@favolotto.local

# ---------------------------------------------------------------------------

# NFC driver -> build tag
tag_pn532  := pn532
tag_serial := nfc_serial
ALL_TAGS   := $(tag_pn532) $(tag_serial)

empty :=
space := $(empty) $(empty)
comma := ,
ALL_TAGS_CSV := $(subst $(space),$(comma),$(ALL_TAGS))

unknown_nfc := $(filter-out pn532 serial,$(NFC))
ifneq ($(unknown_nfc),)
$(error unknown NFC driver(s): $(unknown_nfc); valid: pn532 serial)
endif

TAGS := $(foreach d,$(NFC),$(tag_$(d)))

# pn532 uses libnfc through cgo; everything else is pure Go.
ifneq ($(filter pn532,$(NFC)),)
CGO := 1
else
CGO := 0
endif

# Cross compiler, only needed for cgo (pn532). SYSROOT points to a copy of
# the Rpi root filesystem with libnfc-dev installed (defaults to RASPBIAN_ROOTFS).
CC_arm   := arm-linux-gnueabihf-gcc
CC_arm64 := aarch64-linux-gnu-gcc
SYSROOT  ?= $(RASPBIAN_ROOTFS)
CROSS_CGO := CC=$(CC_$(GOARCH)) \
	$(if $(SYSROOT),CGO_CFLAGS="--sysroot=$(SYSROOT)" CGO_LDFLAGS="--sysroot=$(SYSROOT)")

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
GOBUILD  = go build -trimpath -ldflags="$(LDFLAGS)" -tags "$(TAGS)"

# Debian package. Raspberry Pi OS armhf is ARMv6, as GOARM=6.
DEB_ARCH_arm   := armhf
DEB_ARCH_arm64 := arm64
DEB_ARCH    := $(DEB_ARCH_$(GOARCH))
# Debian versions must start with a digit and here have no '-'
DEB_VERSION := $(shell echo '$(VERSION)' | sed -e 's/^v//' -e 's/-/+/g' -e '/^[0-9]/!s/^/0~git/')
DEB         := $(BUILD_DIR)/$(BINARY)_$(DEB_VERSION)_$(DEB_ARCH).deb
DEB_DEPENDS := mpg321 | mpg123$(if $(filter pn532,$(NFC)),$(comma) libnfc6)
DEB_MAINTAINER ?= $(or $(shell git config user.name),favolotto) <$(or $(shell git config user.email),favolotto@localhost)>
PKG_DIR     := $(BUILD_DIR)/pkg
PKG_ROOT    := $(PKG_DIR)/root
PKG_CTRL    := $(PKG_DIR)/control
TAR_ROOT    := tar --owner=0 --group=0 --numeric-owner --sort=name -czf

WEB_DIR   := web
WEB_DIST  := $(WEB_DIR)/dist/index.html
WEB_DEPS  := $(WEB_DIR)/node_modules/.package-lock.json
WEB_SRC   := $(shell find $(WEB_DIR)/src $(WEB_DIR)/public -type f 2>/dev/null) \
	$(addprefix $(WEB_DIR)/,index.html vite.config.js package.json package-lock.json)
WEB_BUILD := $(if $(NO_WEB),,$(WEB_DIST))

.DEFAULT_GOAL := build

$(WEB_DEPS): $(WEB_DIR)/package.json $(WEB_DIR)/package-lock.json
	cd $(WEB_DIR) && npm ci
	@touch $@

$(WEB_DIST): $(WEB_DEPS) $(WEB_SRC)
	find $(WEB_DIR)/dist -mindepth 1 ! -name .gitkeep -delete
	cd $(WEB_DIR) && npm run build

.PHONY: web
web: $(WEB_DIST) ## Build the web interface into web/dist

.PHONY: fake-serial
fake-serial: ## Fake serial NFC reader (socat) on /tmp/ttyTMP0, as in config.example.json
	script/fake_serial

.PHONY: web-dev
web-dev: $(WEB_DEPS) ## Frontend dev server, proxies /api to `make run`
	cd $(WEB_DIR) && npm run dev -- --host

.PHONY: build
build: $(WEB_BUILD) ## Cross compile for the Raspberry Pi
	@mkdir -p $(BUILD_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) GOARM=$(GOARM) CGO_ENABLED=$(CGO) \
		$(if $(filter 1,$(CGO)),$(CROSS_CGO)) \
		$(GOBUILD) -o $(OUT) $(SRC)

.PHONY: native
native: $(WEB_BUILD) ## Build for this machine (e.g. on the Rpi itself)
	@mkdir -p $(BUILD_DIR)
	GOOS= GOARCH= GOARM= CGO_ENABLED=$(CGO) $(GOBUILD) -o $(OUT) $(SRC)

.PHONY: run
run: $(WEB_BUILD) ## Run in development mode with CONFIG
	go run -tags "$(TAGS)" $(SRC) -config $(CONFIG)

.PHONY: install
install: build ## Build the Debian package for the Rpi (bin/*.deb)
	$(if $(DEB_ARCH),,$(error no Debian architecture for GOARCH=$(GOARCH)))
	rm -rf $(PKG_DIR)
	install -Dm755 $(OUT) $(PKG_ROOT)/usr/bin/$(BINARY)
	install -Dm644 system/favolotto.service $(PKG_ROOT)/usr/lib/systemd/system/favolotto.service
	install -Dm644 system/config.json $(PKG_ROOT)/etc/favolotto/config.json
	install -d $(PKG_ROOT)/var/lib/favolotto/store
	install -d $(PKG_CTRL)
	install -m755 system/debian/postinst system/debian/prerm system/debian/postrm $(PKG_CTRL)/
	echo /etc/favolotto/config.json > $(PKG_CTRL)/conffiles
	printf '%s\n' \
		'Package: $(BINARY)' \
		'Version: $(DEB_VERSION)' \
		'Architecture: $(DEB_ARCH)' \
		'Maintainer: $(DEB_MAINTAINER)' \
		"Installed-Size: $$(du -sk $(PKG_ROOT) | cut -f1)" \
		'Depends: $(DEB_DEPENDS)' \
		'Section: sound' \
		'Priority: optional' \
		'Description: NFC music player for kids' \
		' Plays the mp3 associated to an NFC tag, with a web interface to manage the songs.' \
		> $(PKG_CTRL)/control
	cd $(PKG_ROOT) && $(TAR_ROOT) ../data.tar.gz .
	cd $(PKG_CTRL) && $(TAR_ROOT) ../control.tar.gz .
	echo 2.0 > $(PKG_DIR)/debian-binary
	rm -f $(BUILD_DIR)/$(BINARY)_*.deb
	cd $(PKG_DIR) && ar rc ../$(notdir $(DEB)) debian-binary control.tar.gz data.tar.gz
	rm -rf $(PKG_DIR)
	@echo "package: $(DEB)"

.PHONY: deploy
deploy: install ## From a PC: build the package, copy it to RPI and install it
	scp $(DEB) $(RPI):/tmp/$(notdir $(DEB))
	ssh $(RPI) 'sudo apt-get install -y --reinstall /tmp/$(notdir $(DEB)) && rm /tmp/$(notdir $(DEB))'

.PHONY: test
test: ## Run the tests with all the drivers enabled
	go test -race -shuffle=on -count=1 -tags $(ALL_TAGS_CSV) ./...

.PHONY: check
check: ## Vet every driver combination (none, each one, all)
	go vet ./...
	$(foreach t,$(ALL_TAGS) $(ALL_TAGS_CSV),go vet -tags $(t) ./... &&) true

.PHONY: lint
lint: ## staticcheck, govulncheck and deadcode (tools must be installed)
	staticcheck -tags $(ALL_TAGS_CSV) ./...
	govulncheck -tags $(ALL_TAGS_CSV) ./...
	@out=$$(deadcode -test -tags $(ALL_TAGS_CSV) ./...); echo "$$out"; [ -z "$$out" ]

.PHONY: clean
clean: ## Remove the build output (binary and web/dist)
	rm -rf $(BUILD_DIR)
	find $(WEB_DIR)/dist -mindepth 1 ! -name .gitkeep -delete

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-10s\033[0m %s\n", $$1, $$2}'
	@echo
	@echo "Variables: NFC=\"$(NFC)\" GOARCH=$(GOARCH) GOARM=$(GOARM) CONFIG=$(CONFIG) RPI=$(RPI)"
