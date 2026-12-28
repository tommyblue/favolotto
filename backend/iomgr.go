package favolotto

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/pkg/errors"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/host/v3"
)

// IoMgr owns the GPIOs configured in Config and drives the NFC reset line.
type IoMgr struct {
	rstNfc   <-chan bool
	NfcReset gpio.PinIO // nil if not configured
	NfcIsp   gpio.PinIO // nil if not configured
	Btns     []gpio.PinIO
}

func NewIoMgr(conf Config, rstNfc <-chan bool) (*IoMgr, error) {
	if len(conf.BtnPins) != len(conf.BtnFn) {
		return nil, fmt.Errorf("btn_pins (%d) and btn_fn (%d) must have the same length",
			len(conf.BtnPins), len(conf.BtnFn))
	}

	if _, err := host.Init(); err != nil {
		return nil, errors.Wrap(err, "Unable to init gpio subsystem")
	}

	m := &IoMgr{rstNfc: rstNfc}
	var err error

	if m.NfcReset, err = outPin(conf.NfcReset); err != nil {
		return nil, errors.Wrap(err, "nfc_reset")
	}
	if m.NfcIsp, err = outPin(conf.NfcIsp); err != nil {
		return nil, errors.Wrap(err, "nfc_isp")
	}

	for _, name := range conf.BtnPins {
		p, err := lookupPin(name)
		if err != nil {
			return nil, errors.Wrap(err, "btn_pins")
		}
		if err := p.In(gpio.PullUp, gpio.BothEdges); err != nil {
			return nil, errors.Wrapf(err, "unable to set gpio %s as input", name)
		}
		m.Btns = append(m.Btns, p)
	}

	return m, nil
}

func lookupPin(name string) (gpio.PinIO, error) {
	p := gpioreg.ByName(name)
	if p == nil {
		return nil, fmt.Errorf("unknown gpio %q", name)
	}
	return p, nil
}

// outPin returns the named pin set as output high, or nil if name is empty.
func outPin(name string) (gpio.PinIO, error) {
	if name == "" {
		return nil, nil
	}
	p, err := lookupPin(name)
	if err != nil {
		return nil, err
	}
	if err := p.Out(gpio.High); err != nil {
		return nil, errors.Wrapf(err, "unable to set gpio %s as output", name)
	}
	return p, nil
}

func (m *IoMgr) resetNfc() error {
	if m.NfcReset == nil {
		return errors.New("no reset pin defined")
	}

	for _, level := range []gpio.Level{gpio.High, gpio.Low, gpio.High} {
		if err := m.NfcReset.Out(level); err != nil {
			return errors.Wrap(err, "unable to drive reset pin")
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func (m *IoMgr) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.rstNfc:
			if err := m.resetNfc(); err != nil {
				log.Printf("NFC reset failed: %v", err)
			}
		}
	}
}
