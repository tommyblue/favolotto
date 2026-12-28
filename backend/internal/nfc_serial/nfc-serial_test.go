//go:build nfc_serial

package nfc_serial

import (
	"reflect"
	"testing"
)

func TestExtractFrames(t *testing.T) {
	cases := []struct {
		in      string
		tags    []string
		pending string
	}{
		{"$ABCD#", []string{"ABCD"}, ""},
		{"$AB", nil, "$AB"},
		{"noise$AB\r\nCD#$EF", []string{"AB\r\nCD"}, "$EF"},
		{"$AB\r\n#", []string{"AB"}, ""},
		{"$#", nil, ""},
		{"$A#$B#", []string{"A", "B"}, ""},
		{"$tronc$AB#", []string{"AB"}, ""},
		{"garbage", nil, ""},
	}
	for _, c := range cases {
		tags, pending := extractFrames(c.in)
		if !reflect.DeepEqual(tags, c.tags) || pending != c.pending {
			t.Errorf("extractFrames(%q) = %q, %q; want %q, %q", c.in, tags, pending, c.tags, c.pending)
		}
	}
}
