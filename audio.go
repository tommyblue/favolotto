package favolotto

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tommyblue/favolotto/internal/colors"
)

// List of the possible control commands
var (
	Pause  = "pause"
	Resume = "resume"
	Stop   = "stop"
	Volume = "volume"
)

var volumes = []int{20, 60, 100}

// mpgPlayers are tried in order when no player command is configured.
var mpgPlayers = []string{"mpg321", "mpg123"}

// playerEvent is a playback status change reported by a player.
type playerEvent int

const (
	evStopped playerEvent = iota
	evPaused
	evResumed
	evFinished
)

// player plays one file at a time. Status changes are reported on the
// events channel given to its constructor.
type player interface {
	load(file string, volume int) error
	togglePause()
	stop()
	setVolume(volume int)
	close()
}

// Playback states
const (
	StateStopped = "stopped"
	StatePlaying = "playing"
	StatePaused  = "paused"
)

// AudioStatus is the playback status, as shown by the web interface.
type AudioStatus struct {
	State  string `json:"state"`
	Song   string `json:"song"` // file name, empty when stopped
	Volume int    `json:"volume"`
}

type Audio struct {
	in       <-chan string
	ctrl     <-chan string
	ledColor chan<- colors.Color

	player player
	events chan playerEvent

	// written only by Run; mu guards them for Status
	mu          sync.Mutex
	currentFile string
	state       string
	volume      int
}

// Status returns the current playback status; safe for concurrent use.
func (a *Audio) Status() AudioStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := AudioStatus{State: a.state, Volume: a.volume}
	if a.currentFile != "" {
		st.Song = filepath.Base(a.currentFile)
	}
	return st
}

func (a *Audio) setState(state, file string) {
	a.mu.Lock()
	a.state, a.currentFile = state, file
	a.mu.Unlock()
}

// NewAudio starts the audio player. With an empty playerCmd it uses mpg321 or
// mpg123 in remote control mode; otherwise playerCmd is a command line (e.g.
// "ffplay -nodisp -autoexit") run with the file to play as last argument.
func NewAudio(playerCmd string, in <-chan string, ctrl <-chan string, ledColor chan<- colors.Color) (*Audio, error) {
	a := &Audio{
		in:       in,
		ctrl:     ctrl,
		ledColor: ledColor,
		events:   make(chan playerEvent, 16),
		state:    StateStopped,
		volume:   100,
	}

	var err error
	if args := strings.Fields(playerCmd); len(args) > 0 {
		a.player, err = newCmdPlayer(args, a.events)
	} else {
		a.player, err = newMpgPlayer(a.events)
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func newMpgPlayer(events chan<- playerEvent) (player, error) {
	for _, name := range mpgPlayers {
		if _, err := exec.LookPath(name); err == nil {
			return startMpgPlayer(name, events)
		}
	}
	return nil, fmt.Errorf("no audio player found among %v", mpgPlayers)
}

func (a *Audio) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			a.player.close()
			log.Println("Audio context done")
			return
		case ev := <-a.events:
			a.onEvent(ev)
		case fname := <-a.in:
			a.play(fname)
		case ctrlCmd := <-a.ctrl:
			a.control(ctrlCmd)
		}
	}
}

func (a *Audio) onEvent(ev playerEvent) {
	switch ev {
	case evStopped:
		log.Println("Audio stopped")
		a.setState(StateStopped, "")
		a.ledColor <- colors.Black
	case evPaused:
		log.Println("Audio paused")
		a.setState(StatePaused, a.currentFile)
		a.ledColor <- colors.Blue
	case evResumed:
		log.Println("Audio resumed")
		a.setState(StatePlaying, a.currentFile)
		a.ledColor <- colors.Green
	case evFinished:
		log.Println("Audio finished")
		a.setState(StateStopped, "")
		a.ledColor <- colors.Black
	}
}

func (a *Audio) play(fname string) {
	// TODO: if the file is the same but the audio is paused, resume it
	if a.currentFile == fname {
		log.Println("Same audio file requested")
		return
	}
	log.Println("Audio file requested: ", fname)

	if _, err := os.Stat(fname); err != nil {
		log.Printf("File %s not available: %v", fname, err)
		a.flash(colors.Red)
		return
	}

	if err := a.player.load(fname, a.volume); err != nil {
		log.Printf("Unable to play %s: %v", fname, err)
		a.flash(colors.Red)
		return
	}
	a.setState(StatePlaying, fname)
	a.ledColor <- colors.Green
}

func (a *Audio) control(cmd string) {
	switch cmd {
	case Pause:
		// toggles, as the hardware button; the state is updated on the player event
		a.player.togglePause()
	case Resume:
		if a.state != StatePaused {
			log.Println("Resume ignored: not paused")
			return
		}
		a.player.togglePause()
	case Stop:
		a.player.stop()
		a.setState(StateStopped, "")
	case Volume:
		volume := volumes[0]
		for i, v := range volumes {
			if v == a.volume {
				volume = volumes[(i+1)%len(volumes)]
				break
			}
		}
		a.mu.Lock()
		a.volume = volume
		a.mu.Unlock()
		log.Printf("Volume set to %d", volume)
		a.player.setVolume(volume)
	default:
		log.Println("Unknown control command:", cmd)
	}
}

// flash shows color for 2 seconds.
func (a *Audio) flash(color colors.Color) {
	a.ledColor <- color
	go func() {
		time.Sleep(2 * time.Second)
		a.ledColor <- colors.Black
	}()
}
