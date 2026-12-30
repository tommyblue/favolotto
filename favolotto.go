package favolotto

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/tommyblue/favolotto/internal/colors"
	"github.com/tommyblue/favolotto/internal/nfc_serial"
)

type Config struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Store       string `json:"store"`
	Development bool   `json:"development"`
	// Audio player used in development mode: command line, the file to play
	// is added as last argument. Empty: mpg321/mpg123 as on the Rpi.
	DevPlayer string   `json:"dev_player"`
	BtnPins   []string `json:"btn_pins"`
	BtnFn     []string `json:"btn_fn"`
	NfcDriver string   `json:"nfc_driver"`
	NfcReset  string   `json:"nfc_reset"`
	NfcIsp    string   `json:"nfc_isp"`
	// Serial port of the reader, used only by the "serial" NFC driver
	NfcSerial nfc_serial.Config `json:"nfc_serial"`
}

type Favolotto struct {
	config Config
}

func New(config Config) *Favolotto {
	return &Favolotto{config: config}
}

// runner is a component running until the context is done.
type runner interface {
	Run(ctx context.Context)
}

// runnerFunc adapts a function to the runner interface.
type runnerFunc func(ctx context.Context)

func (f runnerFunc) Run(ctx context.Context) { f(ctx) }

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func (f *Favolotto) Run(ctx context.Context) error {
	f.config.Log()

	inNfc := make(chan string)          // NFC tag IDs
	rstNfc := make(chan bool)           // NFC reader reset requests
	inFname := make(chan string)        // audio files to play
	ctrl := make(chan string)           // control commands
	ledColor := make(chan colors.Color) // LED colors

	playerCmd := "" // mpg321/mpg123
	if f.config.Development {
		playerCmd = f.config.DevPlayer
	}

	store := must(NewStore(f.config.Store, inNfc, inFname))
	audio := must(NewAudio(playerCmd, inFname, ctrl, ledColor))
	runners := []runner{
		store,
		audio,
		NewHTTPServer(f.config.Host, f.config.Port, store, audio, inFname, ctrl),
	}

	if f.config.Development {
		log.Println("Development mode: GPIO, LED and buttons disabled, NFC optional")
		go devConsole(ctrl, ledColor, inNfc)
		runners = append(runners,
			runnerFunc(func(ctx context.Context) { logColors(ctx, ledColor) }),
			runnerFunc(func(ctx context.Context) { ignoreResets(ctx, rstNfc) }),
			// The reader is optional: e.g. a fake serial port (script/fake_serial).
			runnerFunc(func(ctx context.Context) {
				if f.config.NfcDriver == "" {
					log.Println("No NFC driver configured, use the console 't <id>'")
					return
				}
				nfc, err := NewNFC(f.config, inNfc, rstNfc)
				if err != nil {
					log.Printf("NFC reader not available, use the console 't <id>': %v", err)
					return
				}
				nfc.Run(ctx)
			}),
		)
	} else {
		iomgr := must(NewIoMgr(f.config, rstNfc))
		runners = append(runners,
			iomgr,
			NewLED(ledColor),
			NewButtons(ctrl, f.config.BtnFn, iomgr.Btns),
			// NewNFC blocks until iomgr is running, when it resets the reader.
			runnerFunc(func(ctx context.Context) {
				must(NewNFC(f.config, inNfc, rstNfc)).Run(ctx)
			}),
		)
	}

	var wg sync.WaitGroup
	for _, r := range runners {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Run(ctx)
		}()
	}
	wg.Wait()

	return nil
}

// logColors replaces the LED in development mode.
func logColors(ctx context.Context, ledColor <-chan colors.Color) {
	for {
		select {
		case <-ctx.Done():
			return
		case c := <-ledColor:
			log.Printf("LED color: %d", c)
		}
	}
}

// ignoreResets replaces IoMgr in development mode, where there is no GPIO.
func ignoreResets(ctx context.Context, rstNfc <-chan bool) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-rstNfc:
			log.Println("NFC reset requested (ignored in development mode)")
		}
	}
}

// devConsole reads control commands from stdin.
func devConsole(ctrl chan<- string, ledColor chan<- colors.Color, inNfc chan<- string) {
	ledKeys := map[string]colors.Color{
		"1": colors.Red,
		"2": colors.Green,
		"3": colors.Blue,
		"4": colors.Brown,
		"5": colors.White,
		"6": colors.Violet,
		"7": colors.Black,
	}
	ctrlKeys := map[string]string{
		"p": Pause,
		"r": Resume,
		"s": Stop,
		"v": Volume,
	}

	fmt.Println("Control mode: 'p' pause, 'r' resume, 's' stop, 'v' volume, '1'-'7' LED color, 't <id>' read NFC tag")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		s := scanner.Text()
		if tag, ok := strings.CutPrefix(s, "t "); ok && strings.TrimSpace(tag) != "" {
			inNfc <- strings.TrimSpace(tag)
		} else if c, ok := ledKeys[s]; ok {
			ledColor <- c
		} else if cmd, ok := ctrlKeys[s]; ok {
			ctrl <- cmd
		} else {
			fmt.Println("Unknown command")
		}
	}
}
