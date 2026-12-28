package nfc_serial

import "fmt"

// Config holds the serial port settings of the reader. It is used only by
// the serial driver and has no build tag, so it can always be part of the
// application configuration. Zero values mean the defaults below.
type Config struct {
	Port     string  `json:"port"`      // default /dev/ttyS0
	BaudRate int     `json:"baud_rate"` // default 115200
	DataBits int     `json:"data_bits"` // 5-8, default 8
	Parity   string  `json:"parity"`    // none, odd, even, mark, space; default none
	StopBits float64 `json:"stop_bits"` // 1, 1.5 or 2; default 1
}

var defaults = Config{
	Port:     "/dev/ttyS0",
	BaudRate: 115200,
	DataBits: 8,
	Parity:   "none",
	StopBits: 1,
}

// WithDefaults returns c with the defaults in place of the zero values,
// or an error if a setting is not valid.
func (c Config) WithDefaults() (Config, error) {
	if c.Port == "" {
		c.Port = defaults.Port
	}
	if c.BaudRate == 0 {
		c.BaudRate = defaults.BaudRate
	}
	if c.DataBits == 0 {
		c.DataBits = defaults.DataBits
	}
	if c.Parity == "" {
		c.Parity = defaults.Parity
	}
	if c.StopBits == 0 {
		c.StopBits = defaults.StopBits
	}

	if c.BaudRate < 0 {
		return c, fmt.Errorf("invalid baud_rate %d", c.BaudRate)
	}
	if c.DataBits < 5 || c.DataBits > 8 {
		return c, fmt.Errorf("invalid data_bits %d: must be 5-8", c.DataBits)
	}
	switch c.Parity {
	case "none", "odd", "even", "mark", "space":
	default:
		return c, fmt.Errorf("invalid parity %q: must be none, odd, even, mark or space", c.Parity)
	}
	switch c.StopBits {
	case 1, 1.5, 2:
	default:
		return c, fmt.Errorf("invalid stop_bits %v: must be 1, 1.5 or 2", c.StopBits)
	}
	return c, nil
}

func (c Config) String() string {
	return fmt.Sprintf("%s %d %d%c%v", c.Port, c.BaudRate, c.DataBits, c.Parity[0]-'a'+'A', c.StopBits)
}
