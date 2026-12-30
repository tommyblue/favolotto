package favolotto

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strings"
)

// mpgPlayer drives mpg321/mpg123 in remote control mode (-R).
type mpgPlayer struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
}

func startMpgPlayer(name string, events chan<- playerEvent) (*mpgPlayer, error) {
	cmd := exec.Command(name, "-R", "control")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("error opening %s stdin: %w", name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("error opening %s stdout: %w", name, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("error starting %s: %w", name, err)
	}
	log.Printf("Audio player: %s (remote control)", name)

	/* Read command output
	Specs from /usr/share/doc/mpg321/README.remote:

	@R MPG123
	mpg123 tagline. Output at startup.

	@I mp3-filename
	Prints out the filename of the mp3 file, minus the extension, or its ID3
	informations if available, in the form <title> <artist> <album>
	<year> <comment> <genre>.
	Happens after an mp3 file has been loaded.

	@S <a> <b> <c> <d> <e> <f> <g> <h> <i> <j> <k> <l>
	Outputs information about the mp3 file after loading.
	<a>: version of the mp3 file. Currently always 1.0 with madlib, but don't
		depend on it, particularly if you intend portability to mpg123 as well.
		Float/string.
	<b>: layer: 1, 2, or 3. Integer.
	<c>: Samplerate. Integer.
	<d>: Mode string. String.
	<e>: Mode extension. Integer.
	<f>: Bytes per frame (estimate, particularly if the stream is VBR). Integer.
	<g>: Number of channels (1 or 2, usually). Integer.
	<h>: Is stream copyrighted? (1 or 0). Integer.
	<i>: Is stream CRC protected? (1 or 0). Integer.
	<j>: Emphasis. Integer.
	<k>: Bitrate, in kbps. (i.e., 128.) Integer.
	<l>: Extension. Integer.

	@F <current-frame> <frames-remaining> <current-time> <time-remaining>
	Frame decoding status updates (once per frame).
	Current-frame and frames-remaining are integers; current-time and
	time-remaining floating point numbers with two decimal places.

	@P {0, 1, 2, 3}
	Stop/pause status.
	0 - Playing has stopped. When 'STOP' is entered, or the mp3 file is finished.
	1 - Playing is paused. Enter 'PAUSE' or 'P' to continue.
	2 - Playing has begun again.
	3 - Song has ended.

	@E <message>
	Unknown command or missing parameter.
	*/
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			status, ok := strings.CutPrefix(scanner.Text(), "@P")
			if !ok {
				continue
			}
			switch strings.TrimSpace(status) {
			case "0":
				events <- evStopped
			case "1":
				events <- evPaused
			case "2":
				events <- evResumed
			case "3":
				events <- evFinished
			}
		}
	}()

	return &mpgPlayer{cmd: cmd, stdin: stdin}, nil
}

func (p *mpgPlayer) send(format string, args ...any) {
	if _, err := fmt.Fprintf(p.stdin, format+"\n", args...); err != nil {
		log.Printf("error sending command to the player: %v", err)
	}
}

func (p *mpgPlayer) load(file string, volume int) error {
	p.send("LOAD %s", file)
	p.send("GAIN %d", volume)
	return nil
}

func (p *mpgPlayer) togglePause()         { p.send("PAUSE") }
func (p *mpgPlayer) stop()                { p.send("STOP") }
func (p *mpgPlayer) setVolume(volume int) { p.send("GAIN %d", volume) }

func (p *mpgPlayer) close() {
	p.cmd.Process.Kill()
	p.cmd.Wait()
}
