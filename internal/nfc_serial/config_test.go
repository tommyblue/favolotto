package nfc_serial

import "testing"

func TestConfigDefaults(t *testing.T) {
	c, err := Config{}.WithDefaults()
	if err != nil {
		t.Fatal(err)
	}
	if c != defaults {
		t.Errorf("got %+v, want %+v", c, defaults)
	}
	if got := c.String(); got != "/dev/ttyS0 115200 8N1" {
		t.Errorf("String() = %q", got)
	}

	c, err = Config{Port: "/dev/ttyAMA0", BaudRate: 9600, Parity: "even", StopBits: 2}.WithDefaults()
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "/dev/ttyAMA0" || c.BaudRate != 9600 || c.DataBits != 8 || c.Parity != "even" || c.StopBits != 2 {
		t.Errorf("overrides lost: %+v", c)
	}
}

func TestConfigInvalid(t *testing.T) {
	for _, c := range []Config{
		{BaudRate: -1},
		{DataBits: 9},
		{Parity: "foo"},
		{StopBits: 3},
	} {
		if _, err := c.WithDefaults(); err == nil {
			t.Errorf("%+v: expected an error", c)
		}
	}
}
