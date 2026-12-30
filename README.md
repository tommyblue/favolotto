# Favolotto

![Favolotto](favolotto.png)

## Hardware

- [Raspberry Pi Zero 2 W](https://www.raspberrypi.com/products/raspberry-pi-zero-2-w/) or [Raspberry Pi Zero W](https://www.raspberrypi.com/products/raspberry-pi-zero-w/)
- [Keyestudio 5V ReSpeaker 2-Mic Pi HAT V1.0](https://www.keyestudio.com/products/keyestudio-5v-respeaker-2-mic-pi-hat-v10-expansion-board-for-raspberry-pi-3b-4b)
- NFC reader: PN532 (I2C) or a serial (UART) reader
- Optional push buttons (pause/volume/...)
- 3 Watt speaker
- MicroSD card
- Power bank
- Adehesive NFC tags (Ntag 215)
- 3D printed case

## Software

Use [Raspberry Pi Imager](https://www.raspberrypi.com/software/) to prepare the MicroSD card with the Raspberry Pi OS Lite 64bit, using custom setup to configure wireless settings. Also, enable SSH.
Boot the Rpi with the SD card inserted and connecto to it through SSH.
Run `sudo raspi-config`and enable I2C (`Interface Options > I2C`). Don't forget to expand the filesystem from `Advanced Options > Expand Filesystem`.

### I2C

Before starting, enable I2C running `sudo raspi-config` and going to `Interface Options > I2C > Enable`, then reboot.  
You should then see the I2C module loaded with `lsmod | grep i2c`.

If not, try loading the modules manually:

```sh
sudo modprobe i2c-dev
sudo modprobe i2c-bcm2835
```

### Audio hat

Install the I2C package and check the sound hat is correctly detected (the detected value in the matrix could be different):

```sh
sudo apt install -y i2c-tools git
sudo i2cdetect -y 1

     0  1  2  3  4  5  6  7  8  9  a  b  c  d  e  f
00:                         -- -- -- -- -- -- -- --
10: -- -- -- -- -- -- -- -- -- -- 1a -- -- -- -- --
20: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
30: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
40: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
50: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
60: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
70: -- -- -- -- -- -- -- --
```

Install the hat drivers:

```sh
git clone https://github.com/waveshare/WM8960-Audio-HAT
cd WM8960-Audio-HAT/
sudo ./install.sh
```

Edit the configuration with `sudo vi /boot/firmware/config.txt` and add:

```
dtparam=audio=off # this is already present with "on", change it
dtoverlay=wm8960-soundcard
```

After `reboot`, you shoud see the sound card:

```sh
$ aplay -l

**** List of PLAYBACK Hardware Devices ****
card 0: wm8960soundcard [wm8960-soundcard], device 0: 3f203000.i2s-wm8960-hifi wm8960-hifi-0 [3f203000.i2s-wm8960-hifi wm8960-hifi-0]
  Subdevices: 1/1
  Subdevice #0: subdevice #0
card 1: vc4hdmi [vc4-hdmi], device 0: MAI PCM i2s-hifi-0 [MAI PCM i2s-hifi-0]
  Subdevices: 1/1
  Subdevice #0: subdevice #0
```

Copy an mp3 file to the Rpi and check it works with `mpg321 file.mp3` (`sudo apt install mpg321` if it is not available). If you don't hear anything, check the volume with `alsamixer` (use `m` to mute/unmute channels).

### NFC

#### PN532 module

![PN532](PN532.jpg)

Connect the module to the Rpi via I2C. The audio hat exposes the I2C port. Follow the correct order:

| PN532 | Raspberry Pi Zero    |
| ----- | -------------------- |
| VCC   | 3.3V (Pin 1)         |
| GND   | GND (Pin 6)          |
| SDA   | SDA1 - GPIO2 (Pin 3) |
| SCL   | SCL1 - GPIO3 (Pin 5) |

> **Do not forget to set the module to I2C changing the switches to 1-0.**

You should now see the device at the 0x24 or 0x48 address (0x24 in this example):

```sh
$ sudo i2cdetect -y 1

     0  1  2  3  4  5  6  7  8  9  a  b  c  d  e  f
00:                         -- -- -- -- -- -- -- --
10: -- -- -- -- -- -- -- -- -- -- UU -- -- -- -- --
20: -- -- -- -- 24 -- -- -- -- -- -- -- -- -- -- --
30: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
40: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
50: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
60: -- -- -- -- -- -- -- -- -- -- -- -- -- -- -- --
70: -- -- -- -- -- -- -- --
```

At this point you must configure the module editing the file `/etc/nfc/libnfc.conf`, adding/updating with:

```
allow_autoscan = true
device.connstring = "pn532_i2c:/dev/i2c-1"
# Uncomment the following line to enable verbose logging
#log_level = 3

```

Install the required packages:

```sh
sudo apt install libnfc6 libnfc-bin libnfc-dev libnfc-examples
```

Check the device:

```sh
$ nfc-list
nfc-list uses libnfc 1.8.0
NFC device:  opened
```

If everything is ok, you can try reading a tag with `nfc-poll`:

```sh
$ nfc-poll
nfc-poll uses libnfc 1.8.0
NFC reader:  opened
NFC device will poll during 36000 ms (20 pollings of 300 ms for 6 modulations)
ISO/IEC 14443A (106 kbps) target:
    ATQA (SENS_RES): 00  44
       UID (NFCID1): 04  82  28  3a  bf  2a  81
      SAK (SEL_RES): 00
Waiting for card removing...nfc_initiator_target_is_present: Target Released
done.
```

#### Serial (UART) reader

As an alternative to the PN532, Favolotto can use an NFC reader that sends the tag UID over the serial port. The reader must send each tag framed as `$<UID>#` (whitespace around the UID is ignored). By default the port is `/dev/ttyS0` at 115200 baud, 8N1; change it with `nfc_serial` in the configuration (see below).

| Reader | Raspberry Pi Zero          |
| ------ | -------------------------- |
| VCC    | 3.3V                       |
| GND    | GND                        |
| TX     | RXD - GPIO15 (Pin 10)      |
| RX     | TXD - GPIO14 (Pin 8)       |
| RESET  | any GPIO, e.g. GPIO4 (Pin 7) |
| ISP    | any GPIO, e.g. GPIO27 (Pin 13) |

Enable the UART with `sudo raspi-config`, `Interface Options > Serial Port`: answer **No** to the login shell and **Yes** to the serial port hardware, then reboot.

At startup Favolotto pulses the RESET line (high → low → high, 200ms each) and keeps ISP high, so the reader boots in normal mode. Set the pins with `nfc_reset` and `nfc_isp` in the configuration (see below); if `nfc_reset` is empty no reset is done.

To test without hardware see *Fake serial reader* below.

### Application

Favolotto is a single Go program: it reads the NFC tags, plays the associated mp3 with `mpg321` (or `mpg123`), drives the LEDs of the audio hat and serves both the web interface and its HTTP API. No web server is needed on the Rpi.

| Path            | Content                                                            |
| --------------- | ------------------------------------------------------------------ |
| `cmd/favolotto` | `main`: flags and configuration                                    |
| `*.go`          | Components: store, audio, HTTP server, NFC, buttons, LED, GPIO     |
| `internal/`     | NFC drivers (`pn532`, `nfc_serial`) and LED colors                 |
| `web/`          | Web interface (Vue + Vite), built into `web/dist` and embedded in the binary |
| `store/`        | Demo songs and `metadata.json`                                     |
| `system/`       | systemd unit, Rpi configuration and Debian package scripts         |
| `script/`       | Helper scripts for the serial NFC reader                           |

#### Build

Everything goes through the `Makefile` (`make help` lists the targets). Building needs Go and, for the web interface, Node.js/npm:

| Command                     | Description                                                          |
| --------------------------- | -------------------------------------------------------------------- |
| `make`                      | Build the web interface and cross compile for the Rpi into `bin/favolotto` |
| `make web`                  | Build only the web interface (`web/dist`), when its sources changed  |
| `make native`               | Build for the current machine (e.g. directly on the Rpi)             |
| `make run`                  | Run in development mode with `config.example.json` (`CONFIG=...` to change) |
| `make install`              | Cross compile and build the Debian package `bin/favolotto_<version>_<arch>.deb` |
| `make deploy RPI=pi@host`   | From a PC: build the package, copy it to the Rpi and install it      |
| `make test` / `check` / `lint` | Tests, `go vet` of every driver combination, linters (as in CI)   |

The NFC drivers to compile in are chosen with `NFC` (default `serial`), and only those can be selected in the configuration:

| `NFC`    | `nfc_driver` | Notes                                                     |
| -------- | ------------ | --------------------------------------------------------- |
| `serial` | `serial`     | Pure Go, cross compiles without any toolchain             |
| `pn532`  | `pn532`      | Needs libnfc and cgo                                      |

```sh
make                       # serial driver, for Rpi Zero (GOARCH=arm GOARM=6)
make GOARCH=arm64          # 64 bit Raspberry Pi OS
make NFC="pn532 serial"    # both drivers
```

Cross compiling with `pn532` needs the `arm-linux-gnueabihf-gcc` (or `aarch64-linux-gnu-gcc`) cross compiler and a copy of the Rpi root filesystem with `libnfc-dev`, passed as `SYSROOT=...` (or the `RASPBIAN_ROOTFS` environment variable). Alternatively build it on the Rpi with `make native NFC=pn532` (it needs npm too; or run `make web` on a PC, copy `web/dist` and add `NO_WEB=1`).

#### Debian package

`make install` builds `bin/favolotto_<version>_<arch>.deb` (`armhf`, or `arm64` with `GOARCH=arm64`; the version comes from `git describe`). It needs only `tar` and `ar`, not `dpkg`. Copy it to the Rpi and install it with:

```sh
sudo apt install ./favolotto_<version>_armhf.deb
```

or do both from the PC with `make deploy RPI=pi@host`. The package contains:

| Path                                     | Content                                                   |
| ---------------------------------------- | --------------------------------------------------------- |
| `/usr/bin/favolotto`                     | The binary                                                |
| `/usr/lib/systemd/system/favolotto.service` | systemd unit, enabled and restarted at every install   |
| `/etc/favolotto/config.json`             | Configuration, from `system/config.json`; kept on upgrade if edited |
| `/var/lib/favolotto/store`               | Songs and `metadata.json`                                 |

It depends on `mpg321` (or `mpg123`), plus `libnfc6` when built with `NFC=pn532`. If you installed favolotto by hand before, remove `/usr/local/bin/favolotto` and any `/etc/systemd/system/favolotto.service`, which would override the packaged unit.

#### Configuration

Copy `config.example.json` and edit it:

```json
{
    "host": "0.0.0.0",
    "port": 3000,
    "store": "./store",
    "development": false,
    "nfc_driver": "serial",
    "nfc_serial": {
        "port": "/dev/ttyS0",
        "baud_rate": 115200
    },
    "nfc_reset": "GPIO4",
    "nfc_isp": "GPIO27",
    "btn_pins": ["GPIO17", "GPIO12", "GPIO13"],
    "btn_fn": ["volume", "pause", "stop"]
}
```

| Key           | Description                                                                 |
| ------------- | --------------------------------------------------------------------------- |
| `host`/`port` | Address of the web interface and API (use port 80 on the Rpi to open it as `http://favolotto.local`) |
| `store`       | Folder with the mp3 files and `metadata.json` (created if missing)          |
| `development` | `true` disables GPIO, LED and buttons; the NFC reader becomes optional, see below |
| `dev_player`  | Only in development mode: command used to play the songs, the file is added as last argument (e.g. `ffplay -nodisp -autoexit -loglevel quiet`, `mpv --no-video`). Empty: `mpg321`/`mpg123` as on the Rpi |
| `nfc_driver`  | `pn532` or `serial`; must be compiled in (see build tags)                   |
| `nfc_serial`  | Serial port of the reader, used only with `"nfc_driver": "serial"`: `port` (default `/dev/ttyS0`), `baud_rate` (115200), `data_bits` (8), `parity` (`none`, `odd`, `even`, `mark`, `space`; default `none`), `stop_bits` (1, 1.5 or 2; default 1). Missing keys take the default |
| `nfc_reset`   | GPIO connected to the reader reset, empty for none                          |
| `nfc_isp`     | GPIO connected to the reader ISP, kept high; empty for none                 |
| `btn_pins`    | GPIOs of the buttons (input with pull-up, pressed = low)                    |
| `btn_fn`      | Command sent when the button at the same index is released: `pause`, `resume`, `stop`, `volume`. Must have the same length as `btn_pins` |

GPIO names are the ones of [periph.io](https://periph.io/): `GPIO4`, `4` or the header pin `P1_7` are all valid. `pause` toggles pause/play, `resume` resumes only a paused song, `stop` stops it; `volume` cycles between 20%, 60% and 100%.

Run it with:

```sh
favolotto -config config.json
```

#### Development mode

With `"development": true` GPIO, LED and buttons are not initialized and the NFC reader is optional, so the backend runs on any PC. Songs are played with `dev_player` if set (pause/resume work through SIGSTOP/SIGCONT, the volume can not be changed), otherwise with `mpg321`/`mpg123`. The LED colors are printed in the log and you can send commands from the terminal: `p` pause, `r` resume, `s` stop, `v` volume, `1`-`7` LED color, `t <id>` simulate reading the NFC tag `<id>`.

`make run` starts the application in development mode at `http://localhost:3000`. The web interface has three pages: *Songs* (upload and delete songs), *Player* (play a song chosen from the list, pause/resume, stop, volume) and *Read tags* (the last tags read; a tag without a song can be associated with one click). To work on the web interface with hot reload, run `make run` and, in another terminal, `make web-dev`: the Vite dev server (`http://localhost:5173`) forwards `/api` to port 3000.

#### Fake serial reader

In development mode the NFC driver is optional: if it can not be opened Favolotto logs a warning and goes on, and the reset requests are ignored. To test the serial driver without hardware, `make fake-serial` (it needs `socat`) creates a fake reader on `/tmp/ttyTMP0`, the port in `config.example.json`, and sends each tag ID you type, framed as `$<id>#`:

```sh
make fake-serial      # terminal 1: start it first, then type e.g. 04a1b2c3 + enter
make run              # terminal 2
```

`script/fake_serial /dev/some/port` uses another port.

`NO_WEB=1` skips the npm build: the binary embeds whatever is in `web/dist`, and shows a "not built" page if it is empty.

#### HTTP API

| Method   | Path                    | Description                                                    |
| -------- | ----------------------- | -------------------------------------------------------------- |
| `GET`    | `/api/v1/songs`         | List of the songs and their NFC tags                           |
| `GET`    | `/api/v1/tags`          | Last 50 NFC tags read, newest first, with time (`read_at`) and associated song (`song`, empty if none) |
| `GET`    | `/api/v1/tags/current`  | Last NFC tag read (reset after 5 seconds without reads)        |
| `PUT`    | `/api/v1/song`          | Multipart form with `song` (file) and `nfc_tag`: upload a song, replacing the one associated to the tag |
| `DELETE` | `/api/v1/song`          | JSON body `{"nfc_tag": "..."}`: delete the song of the tag     |
| `GET`    | `/api/v1/player`        | Playback status: `{"state": "playing"\|"paused"\|"stopped", "song": "...", "volume": 100}` |
| `POST`   | `/api/v1/player/play`   | JSON body `{"nfc_tag": "..."}`: play the song of the tag, as if the tag was read |
| `POST`   | `/api/v1/player/{cmd}`  | `cmd` is `pause`, `resume`, `stop` or `volume`, as the buttons |

### Result

This is an initial prototype:

![Prototype](prototype.jpg)
