package favolotto

import (
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
)

// Log prints the configuration in use, one setting per line. Settings that
// do not apply (e.g. the serial port with the pn532 driver) are marked so.
func (c Config) Log() {
	p := func(key string, value any) { log.Printf("config: %-12s %v", key, value) }
	orNone := func(s string) string {
		if s == "" {
			return "(none)"
		}
		return s
	}

	p("host", c.Host)
	p("port", c.Port)
	p("store", c.Store)
	p("development", c.Development)
	switch {
	case !c.Development:
		p("dev_player", "(not used outside development mode)")
	case c.DevPlayer == "":
		p("dev_player", "(none: mpg321/mpg123)")
	default:
		p("dev_player", c.DevPlayer)
	}

	drivers := slices.Sorted(maps.Keys(nfcDrivers))
	p("nfc_driver", fmt.Sprintf("%s (compiled in: %s)", c.NfcDriver, orNone(strings.Join(drivers, ", "))))

	if c.NfcDriver == "serial" {
		if serial, err := c.NfcSerial.WithDefaults(); err != nil {
			p("nfc_serial", fmt.Sprintf("invalid: %v", err))
		} else {
			p("nfc_serial", serial)
		}
	} else {
		p("nfc_serial", "(not used by this driver)")
	}

	p("nfc_reset", orNone(c.NfcReset))
	p("nfc_isp", orNone(c.NfcIsp))

	if len(c.BtnPins) == 0 {
		p("buttons", "(none)")
	}
	for i, pin := range c.BtnPins {
		cmd := "(missing in btn_fn)"
		if i < len(c.BtnFn) {
			cmd = c.BtnFn[i]
		}
		p(fmt.Sprintf("button %d", i+1), fmt.Sprintf("%s -> %s", pin, cmd))
	}
}
