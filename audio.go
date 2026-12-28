package favolotto

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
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

type Audio struct {
	in       <-chan string
	ctrl     <-chan string
	ledColor chan<- colors.Color

	player      player
	events      chan playerEvent
	currentFile string
	volume      int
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
		a.ledColor <- colors.Black
	case evPaused:
		log.Println("Audio paused")
		a.ledColor <- colors.Blue
	case evResumed:
		log.Println("Audio resumed")
		a.ledColor <- colors.Green
	case evFinished:
		log.Println("Audio finished")
		a.currentFile = ""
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
	a.currentFile = fname
	a.ledColor <- colors.Green
}

func (a *Audio) control(cmd string) {
	switch cmd {
	case Pause, Resume:
		// pause toggles; the LED is updated on the player event
		a.player.togglePause()
	case Stop:
		a.player.stop()
		a.currentFile = ""
	case Volume:
		for i, v := range volumes {
			if v == a.volume {
				a.volume = volumes[(i+1)%len(volumes)]
				break
			}
		}
		log.Printf("Volume set to %d", a.volume)
		a.player.setVolume(a.volume)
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
