package favolotto

import (
	"sync"
	"time"
)

// maxTagReads is how many NFC reads are kept in memory.
const maxTagReads = 50

// TagRead is an NFC tag read by the reader.
type TagRead struct {
	NfcTag string    `json:"nfc_tag"`
	ReadAt time.Time `json:"read_at"`
	Song   string    `json:"song"` // associated song, empty if none
}

// tagLog keeps the last NFC reads, safe for concurrent use.
type tagLog struct {
	mu    sync.Mutex
	reads []TagRead // oldest first
}

func (l *tagLog) add(tag string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.reads = append(l.reads, TagRead{NfcTag: tag, ReadAt: at})
	if len(l.reads) > maxTagReads {
		l.reads = l.reads[len(l.reads)-maxTagReads:]
	}
}

// list returns the reads, newest first.
func (l *tagLog) list() []TagRead {
	l.mu.Lock()
	defer l.mu.Unlock()

	out := make([]TagRead, len(l.reads))
	for i, r := range l.reads {
		out[len(out)-1-i] = r
	}
	return out
}
