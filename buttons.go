package favolotto

import (
	"context"
	"time"

	"periph.io/x/conn/v3/gpio"
)

const buttonPoll = 100 * time.Millisecond // also acts as debounce

type button struct {
	pin     gpio.PinIO
	cmd     string // control command sent on release
	pressed bool
}

type Buttons struct {
	out  chan<- string
	btns []button
}

// NewButtons pairs each pin with the command at the same index of cmds.
func NewButtons(out chan<- string, cmds []string, pins []gpio.PinIO) *Buttons {
	b := &Buttons{out: out}
	for i, pin := range pins {
		b.btns = append(b.btns, button{pin: pin, cmd: cmds[i]})
	}
	return b
}

func (b *Buttons) Run(ctx context.Context) {
	ticker := time.NewTicker(buttonPoll)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := range b.btns {
				btn := &b.btns[i]
				if btn.pin.Read() == gpio.Low { // active low, pull-up
					btn.pressed = true
				} else if btn.pressed {
					btn.pressed = false
					b.out <- btn.cmd
				}
			}
		}
	}
}
