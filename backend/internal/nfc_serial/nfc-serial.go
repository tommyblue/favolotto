//go:build nfc_serial

package nfc_serial

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/pkg/errors"
	"go.bug.st/serial"
)

const (
	serialPort = "/dev/ttyS0"
	// Time to wait for the reader to come back after a reset pulse.
	resetWait = time.Second
	// Read timeout, so that Run can periodically check the context.
	readTimeout = 500 * time.Millisecond
	// Max buffered bytes without a complete frame before discarding.
	maxFrameBuf = 1024
)

type NFCSerial struct {
	tagChannel chan string
	port       serial.Port
}

func New(rstNfc chan<- bool) (*NFCSerial, error) {
	log.Println("Resetting the reader..")
	rstNfc <- true
	// The reset pulse is asynchronous: wait for the reader to boot.
	time.Sleep(resetWait)

	mode := &serial.Mode{
		BaudRate: 115200,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}
	port, err := serial.Open(serialPort, mode)
	if err != nil {
		return nil, errors.Wrap(err, "Cannot initialize the serial Port")
	}

	if err := port.SetReadTimeout(readTimeout); err != nil {
		port.Close()
		return nil, errors.Wrap(err, "Cannot set serial read timeout")
	}
	if err := port.ResetInputBuffer(); err != nil {
		port.Close()
		return nil, errors.Wrap(err, "Cannot reset serial input buffer")
	}
	if err := port.ResetOutputBuffer(); err != nil {
		port.Close()
		return nil, errors.Wrap(err, "Cannot reset serial output buffer")
	}

	return &NFCSerial{tagChannel: make(chan string, 10), port: port}, nil
}

// extractFrames returns all complete tags found in buf (frames are "$<tag>#")
// and the remaining bytes that may belong to an incomplete frame.
func extractFrames(buf string) ([]string, string) {
	var tags []string
	for {
		start := strings.Index(buf, "$")
		if start == -1 {
			// No frame start: nothing useful to keep.
			return tags, ""
		}
		buf = buf[start:]

		end := strings.Index(buf, "#")
		if end == -1 {
			// Incomplete frame, keep it for the next read.
			return tags, buf
		}

		tag := strings.TrimSpace(buf[1:end])
		// A new start inside the frame means the previous one was truncated.
		if i := strings.LastIndex(tag, "$"); i != -1 {
			tag = strings.TrimSpace(tag[i+1:])
		}
		if tag != "" {
			tags = append(tags, tag)
		}
		buf = buf[end+1:]
	}
}

func (d *NFCSerial) Run(ctx context.Context) error {
	log.Println("NFC over Serial driver is running")

	buff := make([]byte, 240)
	pending := ""
	for {
		if ctx.Err() != nil {
			return nil
		}

		n, err := d.port.Read(buff)
		if err != nil {
			log.Printf("unable to read from Port %v", err)
			return err
		}
		if n == 0 {
			// Read timeout
			continue
		}

		var tags []string
		tags, pending = extractFrames(pending + string(buff[:n]))
		if len(pending) > maxFrameBuf {
			log.Printf("Discarding %d bytes without a frame end", len(pending))
			pending = ""
		}

		for _, tag := range tags {
			select {
			case d.tagChannel <- tag:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func (d *NFCSerial) Stop() error {
	return d.port.Close()
}

func (d *NFCSerial) Read() <-chan string {
	return d.tagChannel
}
