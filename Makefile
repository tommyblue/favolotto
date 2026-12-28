# Favolotto: single entry point for build, run, test and deploy.
# The web interface (web/) is built with npm and embedded in the binary.
#
#   make                       cross compile for the Raspberry Pi (bin/favolotto)
#   make NFC="pn532 serial"    choose the NFC drivers to compile in
#   make native                build for this machine
#   make run                   run in development mode
#   make web-dev               frontend dev server with hot reload (API on :3000)
#   make fake-serial           fake serial NFC reader for `make run`
#   make deploy RPI=pi@host    copy the binary to the Rpi and restart the service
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

# Deploy: ssh destination and install paths on the Rpi
RPI         ?= pi@favolotto.local
INSTALL_BIN ?= /usr/local/bin/$(BINARY)
SERVICE     ?= favolotto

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
install: native ## On the Rpi: build, install and restart the service
	sudo install -m 755 $(OUT) $(INSTALL_BIN)
	sudo systemctl restart $(SERVICE)

.PHONY: deploy
deploy: build ## From a PC: cross compile, copy to RPI and restart the service
	scp $(OUT) $(RPI):/tmp/$(BINARY)
	ssh $(RPI) 'sudo install -m 755 /tmp/$(BINARY) $(INSTALL_BIN) && rm /tmp/$(BINARY) && sudo systemctl restart $(SERVICE)'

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
