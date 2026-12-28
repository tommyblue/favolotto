package favolotto

import (
	"context"
	"fmt"
	"log"
)

type NfcDriver interface {
	Run(ctx context.Context) error
	Stop() error
	Read() <-chan string
}

// nfcFactory builds a driver from the configuration; rstNfc requests a
// hardware reset of the reader.
type nfcFactory func(conf Config, rstNfc chan<- bool) (NfcDriver, error)

// nfcDrivers holds the drivers compiled in, see nfc_<driver>.go and build tags.
var nfcDrivers = map[string]nfcFactory{}

func registerNfcDriver(name string, f nfcFactory) {
	nfcDrivers[name] = f
}

type Nfc struct {
	driver NfcDriver
	in     chan<- string
}

func NewNFC(conf Config, in chan<- string, rstNfc chan<- bool) (*Nfc, error) {
	factory, ok := nfcDrivers[conf.NfcDriver]
	if !ok {
		return nil, fmt.Errorf("NFC driver %q unknown or not enabled by build tags", conf.NfcDriver)
	}

	driver, err := factory(conf, rstNfc)
	if err != nil {
		return nil, fmt.Errorf("init NFC driver %s: %w", conf.NfcDriver, err)
	}

	return &Nfc{in: in, driver: driver}, nil
}

func (n *Nfc) Run(ctx context.Context) {
	go func() {
		if err := n.driver.Run(ctx); err != nil {
			log.Printf("NFC driver stopped: %v", err)
		}
	}()

	for {
		select {
		case tagId := <-n.driver.Read():
			if tagId != "" {
				log.Printf("Tag: %v", tagId)
				n.in <- tagId
			}
		case <-ctx.Done():
			if err := n.driver.Stop(); err != nil {
				log.Printf("Error cleaning up the reader: %v", err)
			}
			return
		}
	}
}
