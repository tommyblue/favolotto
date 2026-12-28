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

type IoMgr struct {
	rstNfc   <-chan bool
	NfcReset *gpio.PinIO
	NfcIsp   *gpio.PinIO
	Btns     []*gpio.PinIO
}

func NewIoMap(conf Config, rstNfc <-chan bool) (*IoMgr, error) {
	if len(conf.BtnPins) != len(conf.BtnFn) {
		return nil, fmt.Errorf("btn_pins (%d) and btn_fn (%d) must have the same length",
			len(conf.BtnPins), len(conf.BtnFn))
	}

	if _, err := host.Init(); err != nil {
		return nil, errors.Wrap(err, "Unable to init gpio subsystem")
	}

	m := IoMgr{rstNfc: rstNfc}

	if conf.NfcReset != "" {
		p := gpioreg.ByName(conf.NfcReset)
		if p == nil {
			return nil, fmt.Errorf("Unable to init gpio NfcReset: %s", conf.NfcReset)
		}

		if err := p.Out(gpio.High); err != nil {
			return nil, errors.Wrap(err, "Unable to set direction gpio NfcReset")
		}

		m.NfcReset = &p
	}

	if conf.NfcIsp != "" {
		p := gpioreg.ByName(conf.NfcIsp)
		if p == nil {
			return nil, fmt.Errorf("Unable to init gpio NfcIsp: %s", conf.NfcIsp)
		}

		if err := p.Out(gpio.High); err != nil {
			return nil, errors.Wrap(err, "Unable to set direction gpio NfcIsp")
		}
		m.NfcIsp = &p
	}

	for _, pinName := range conf.BtnPins {
		p := gpioreg.ByName(pinName)
		if p == nil {
			return nil, fmt.Errorf("Unable to init gpio btn: %s", pinName)
		}

		if err := p.In(gpio.PullUp, gpio.BothEdges); err != nil {
			return nil, errors.Wrapf(err, "Unable to set direction gpio btn %s", pinName)
		}

		m.Btns = append(m.Btns, &p)
	}

	return &m, nil
}

func (b *IoMgr) resetNfc() error {
	if b.NfcReset == nil {
		return errors.New("no reset pin defined")
	}
	rst := *b.NfcReset

	for _, step := range []gpio.Level{gpio.High, gpio.Low, gpio.High} {
		if err := rst.Out(step); err != nil {
			return errors.Wrap(err, "unable to drive reset pin")
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func (b *IoMgr) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.rstNfc:
			if err := b.resetNfc(); err != nil {
				log.Printf("NFC reset failed: %v", err)
			}
		}
	}
}
