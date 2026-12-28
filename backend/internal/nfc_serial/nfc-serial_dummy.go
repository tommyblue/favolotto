//go:build !nfc_serial

package nfc_serial

import (
	"context"
	"log"
)

type Dummy struct{}

func New(rstNfc chan<- bool) (*Dummy, error) {
	return &Dummy{}, nil
}

func (d *Dummy) Run(ctx context.Context) error {
	log.Println("Dummy NFC serial driver is running")
	return nil
}

func (d *Dummy) Stop() error {
	return nil
}

func (d *Dummy) Read() <-chan string {
	return make(chan string)
}
