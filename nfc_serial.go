//go:build nfc_serial

package favolotto

import "github.com/tommyblue/favolotto/internal/nfc_serial"

func init() {
	registerNfcDriver("serial", func(rstNfc chan<- bool) (NfcDriver, error) {
		return nfc_serial.New(rstNfc)
	})
}
