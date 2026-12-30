package favolotto

import (
	"fmt"
	"log"
	"os/exec"
	"sync"
	"syscall"
)

// cmdPlayer runs a command for each file (the file is the last argument).
// Pause and resume use SIGSTOP/SIGCONT; the volume can not be changed.
type cmdPlayer struct {
	args   []string
	events chan<- playerEvent

	mu     sync.Mutex
	cur    *exec.Cmd // nil when nothing is playing
	paused bool
}

func newCmdPlayer(args []string, events chan<- playerEvent) (*cmdPlayer, error) {
	if _, err := exec.LookPath(args[0]); err != nil {
		return nil, fmt.Errorf("audio player %q: %w", args[0], err)
	}
	log.Printf("Audio player: %v + file", args)
	return &cmdPlayer{args: args, events: events}, nil
}

func (p *cmdPlayer) load(file string, _ int) error {
	p.kill() // replaced: no stopped event, the new song is playing

	cmd := exec.Command(p.args[0], append(p.args[1:], file)...)
	if err := cmd.Start(); err != nil {
		return err
	}

	p.mu.Lock()
	p.cur, p.paused = cmd, false
	p.mu.Unlock()

	go func() {
		err := cmd.Wait()
		p.mu.Lock()
		finished := p.cur == cmd // false if stopped or replaced by us
		if finished {
			p.cur = nil
		}
		p.mu.Unlock()
		if finished {
			if err != nil {
				log.Printf("audio player exited: %v", err)
			}
			p.events <- evFinished
		}
	}()
	return nil
}

func (p *cmdPlayer) togglePause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cur == nil {
		return
	}

	sig, ev := syscall.SIGSTOP, evPaused
	if p.paused {
		sig, ev = syscall.SIGCONT, evResumed
	}
	if err := p.cur.Process.Signal(sig); err != nil {
		log.Printf("unable to pause/resume the player: %v", err)
		return
	}
	p.paused = !p.paused
	p.events <- ev
}

func (p *cmdPlayer) stop() {
	if p.kill() {
		p.events <- evStopped
	}
}

// kill terminates the current song, if any, and reports whether there was one.
func (p *cmdPlayer) kill() bool {
	p.mu.Lock()
	cmd := p.cur
	p.cur = nil
	p.mu.Unlock()
	if cmd == nil {
		return false
	}

	cmd.Process.Kill() // SIGKILL terminates a paused (SIGSTOP) process too
	return true
}

func (p *cmdPlayer) setVolume(int) {
	log.Println("volume can not be changed with dev_player")
}

func (p *cmdPlayer) close() { p.stop() }
