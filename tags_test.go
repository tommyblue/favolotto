package favolotto

import (
	"fmt"
	"testing"
	"time"
)

func TestTagLog(t *testing.T) {
	var l tagLog
	if got := l.list(); len(got) != 0 {
		t.Fatalf("empty log: got %v", got)
	}

	start := time.Now()
	for i := range maxTagReads + 5 {
		l.add(fmt.Sprintf("tag%d", i), start.Add(time.Duration(i)*time.Second))
	}

	got := l.list()
	if len(got) != maxTagReads {
		t.Fatalf("len = %d, want %d", len(got), maxTagReads)
	}
	if want := fmt.Sprintf("tag%d", maxTagReads+4); got[0].NfcTag != want {
		t.Errorf("newest = %s, want %s", got[0].NfcTag, want)
	}
	if got[len(got)-1].NfcTag != "tag5" {
		t.Errorf("oldest = %s, want tag5", got[len(got)-1].NfcTag)
	}
}
