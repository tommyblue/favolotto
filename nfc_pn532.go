//go:build pn532

package favolotto

import "github.com/tommyblue/favolotto/internal/pn532"

func init() {
	registerNfcDriver("pn532", func(_ Config, rstNfc chan<- bool) (NfcDriver, error) {
		return pn532.New(rstNfc)
	})
}
