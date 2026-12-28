package favolotto

import (
	"testing"
	"time"
)

func nextEvent(t *testing.T, events <-chan playerEvent) playerEvent {
	t.Helper()
	select {
	case ev := <-events:
		return ev
	case <-time.After(3 * time.Second):
		t.Fatal("no player event")
		return 0
	}
}

func TestCmdPlayer(t *testing.T) {
	events := make(chan playerEvent, 16)

	// "sleep 30 <file>" plays until stopped
	p, err := newCmdPlayer([]string{"sleep", "30"}, events)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.load("1", 100); err != nil {
		t.Fatal(err)
	}
	p.togglePause()
	if ev := nextEvent(t, events); ev != evPaused {
		t.Fatalf("got %v, want paused", ev)
	}
	p.togglePause()
	if ev := nextEvent(t, events); ev != evResumed {
		t.Fatalf("got %v, want resumed", ev)
	}
	// replacing the song does not report it as stopped
	if err := p.load("2", 100); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-events:
		t.Fatalf("unexpected event %v when replacing the song", ev)
	case <-time.After(200 * time.Millisecond):
	}
	p.togglePause()
	nextEvent(t, events) // paused: stop must work on a paused process
	p.stop()
	if ev := nextEvent(t, events); ev != evStopped {
		t.Fatalf("got %v, want stopped", ev)
	}
	select {
	case ev := <-events:
		t.Fatalf("unexpected event %v after stop", ev)
	case <-time.After(200 * time.Millisecond):
	}

	// "true <file>" exits immediately: the song is finished
	p, err = newCmdPlayer([]string{"true"}, events)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.load("song.mp3", 100); err != nil {
		t.Fatal(err)
	}
	if ev := nextEvent(t, events); ev != evFinished {
		t.Fatalf("got %v, want finished", ev)
	}

	if _, err := newCmdPlayer([]string{"no-such-player-xyz"}, events); err == nil {
		t.Fatal("expected an error for a missing player")
	}
}
