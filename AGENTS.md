# AGENTS.md

Guidance for AI coding agents working on this repository.

## Project overview

Favolotto is an NFC-triggered audio player for kids, running on a Raspberry Pi Zero (W / 2 W).
Placing an NFC-tagged figure on the reader plays the MP3 linked to that tag. A web interface
manages the songs, the tag associations and the player.

It is a single Go program (module `github.com/tommyblue/favolotto`). It serves the Vue
frontend too: `web/` is built with npm and embedded in the binary. Everything is built,
run, tested and deployed through the root `Makefile`.

The README is the source of truth for hardware setup, configuration and the HTTP API.

| Path | What it is |
| --- | --- |
| `cmd/favolotto/` | Entry point: reads the JSON config (`-config`) and runs `favolotto.New(cfg).Run(ctx)` |
| `*.go` (root) | Core package `favolotto`: components wired together in `favolotto.go` |
| `internal/pn532/` | PN532 driver (libnfc, cgo), build tag `pn532` |
| `internal/nfc_serial/` | Serial/UART reader driver (pure Go), build tag `nfc_serial` |
| `internal/colors/` | LED colors and effect frames (rainbow, breathe, wipe) |
| `web/` | Vue 3 + Vite + Tailwind 4 frontend; `web/web.go` embeds `web/dist` |
| `system/` | Rpi config (`config.json`), systemd unit, Debian maintainer scripts |
| `script/` | `fake_serial` (socat fake NFC reader for development), `reset_nfc_serial` |
| `store/` | Demo songs and `metadata.json` for development; the folder is git-ignored |

## Architecture

`favolotto.go` starts a list of `runner`s (`Run(ctx)`), each in its own goroutine, connected by channels:

- **NFC** (`nfc.go`): the driver sends tag IDs on `inNfc`; `rstNfc` asks for a hardware reset of the reader.
- **Store** (`store.go`): maps tags to files through `<store>/metadata.json` and sends the file to play on `inFname`.
- **Audio** (`audio.go`): playback state and volume (`20/60/100`). It uses a `player` implementation:
  - `player_mpg.go`: `mpg321`/`mpg123` in remote-control mode (`-R`), used on the Rpi;
  - `player_cmd.go`: any command with the file as last argument (`dev_player`), development only;
    pause/resume via SIGSTOP/SIGCONT, volume not supported.
- **Control commands** (`pause`, `resume`, `stop`, `volume`) arrive on `ctrl` from the buttons, the HTTP API
  or the dev console.
- **IoMgr** (`iomgr.go`): owns the GPIOs from the config (buttons, `nfc_reset`, `nfc_isp`) and pulses the reset line.
- **Buttons** (`buttons.go`): poll the pins (active low, pull-up) and send their `btn_fn` command when released.
- **LED** (`led.go`): drives the 3 APA102 LEDs of the audio HAT over SPI. It receives a `colors.Color`
  on `ledColor`: a fixed color, or an effect (see below).
- **HTTP** (`http.go`): API under `/api/v1/` (songs, tags, current tag, player status and control)
  plus the embedded frontend on `/`. `tags.go` keeps the last 50 NFC reads in memory.

### LED feedback

Colors and effects sent by `audio.go`:

| Event | LED |
| --- | --- |
| song started (`play`) | `RainbowIn`: rainbow running one way while fading in, then green |
| paused | `BlueBreath`: blue dimming twice, then steady blue |
| resumed | green |
| song finished by itself | `RainbowOut`: `RainbowIn` played backwards, then off |
| stopped (`Stop` command) | `WhiteWipe`: white LEDs switching off one at a time, then off |
| file missing / player error | red for 2 seconds |

Effects are values of `colors.Color` mapped in `effects` (`led.go`) to their frames and the color
shown when they end. `LED.loop` plays a frame every `effectFrame` (30 ms, `effectSteps` = 50 frames)
without blocking the channel: a new color interrupts the running effect. To add an effect, add a
`Color` constant and a frame generator in `internal/colors`, then an entry in `effects`.
The frame logic is independent of SPI (`loop` takes a `show` function), so it is tested without hardware.

### mpg123 events

The `@P` status lines of mpg123 (`-R`) don't map one to one to state changes. Checked on mpg123 v1:

- `LOAD` → `@P 2` (reported as `evResumed`, even if the song was not paused)
- `PAUSE` → `@P 1`, again → `@P 2`
- `STOP` → `@P 0`
- natural end of the song → `@P 3` then `@P 0`

`Audio.onEvent` therefore ignores `evResumed` unless paused and `evStopped` when already stopped;
the `Stop` command updates the state and the LED itself. Otherwise the extra events would cut off
the LED effects. `audio_test.go` replays these sequences with a fake player: keep it in sync if
the player behaviour changes. With `-o dummy` mpg123 decodes without real-time timing and every
song ends at once, so use a real output (e.g. with `V 0`) to test it by hand.

### NFC drivers and build tags

Drivers register themselves through `registerNfcDriver` in `init()`, in files protected by build tags:

| Driver (`nfc_driver`) | Build tag | Files | Notes |
| --- | --- | --- | --- |
| `pn532` | `pn532` | `nfc_pn532.go`, `internal/pn532/` | cgo + libnfc (`libnfc-dev`) |
| `serial` | `nfc_serial` | `nfc_serial.go`, `internal/nfc_serial/` | pure Go, default (`NFC ?= serial`) |

To add a driver: implement `NfcDriver` (`nfc.go`), add a `nfc_<name>.go` file with its build tag,
then add the driver to `tag_<name>`, `ALL_TAGS` and the `unknown_nfc` check in the `Makefile`.
The code must compile with no tags, with each tag and with all of them (`make check` does this).

### Development mode

With `"development": true` (see `config.example.json`): no GPIO, LEDs or buttons; the NFC reader is
optional; `dev_player` can replace mpg321/mpg123. A console on stdin accepts `p` `r` `s` `v`
(pause/resume/stop/volume), `1`–`7` (LED color) and `t <id>` (simulate a tag read).

## Commands

```sh
make                      # cross compile for the Rpi (GOARCH=arm GOARM=6) -> bin/favolotto
make NFC="pn532 serial"   # choose the drivers to compile in (pn532 needs the cross toolchain and SYSROOT)
make native               # build for this machine
make run                  # development mode with config.example.json (CONFIG=... to change it)
make fake-serial          # fake serial reader on /tmp/ttyTMP0, start it before `make run`
make web-dev              # Vite dev server with hot reload, proxies /api/v1 to :3000
make install              # Debian package bin/favolotto_<version>_<arch>.deb
make deploy RPI=pi@host   # build the package, copy it to the Rpi and install it
NO_WEB=1 make native      # skip the frontend build (e.g. on the Rpi, without node)
make help                 # all the targets and variables
```

Before considering a change done, run what CI runs (`.github/workflows/ci.yml`, Go 1.24, Node 22):

```sh
make lint check   # staticcheck, govulncheck, deadcode (must print nothing), go vet for every tag combination
make test         # go test -race -shuffle=on with all the tags (needs libnfc-dev for pn532)
make web && make native NFC="pn532 serial" && make install NFC=serial
```

`deadcode` fails CI on any unused function: remove dead code rather than leaving it.
The lint tools are installed with `go install` (see the workflow).

## Conventions

- Go: `gofmt`; wrap errors with `fmt.Errorf("...: %w", err)` or `github.com/pkg/errors`; log with `log`.
  Components stay decoupled: they talk through channels and stop when the context is done.
  Shared state read by the HTTP server is protected by a mutex (see `Audio.Status`, `tagLog`).
- Tests sit next to the code (`*_test.go`); hardware-dependent code is tested through its pure parts
  (config parsing, frame parsing, the command player, LED frames and loop, audio state with a fake player).
- Dependencies are vendored in `vendor/`: after changing `go.mod` run `go mod tidy && go mod vendor`
  and commit the result. Never hand-edit `vendor/`.
- Frontend: Vue 3 SFCs in `web/src/components/` (one page per component), polling via
  `composables/usePolling.js`, HTTP with axios, `@` alias for `web/src`.
- New config fields: add them to `Config` (`favolotto.go`), to `Config.Log` (`config.go`),
  to `config.example.json` and `system/config.json`, and document them in the README.
- The target is a Pi Zero: keep the program light (CPU, memory) and a single self-contained binary.
- Code, comments and docs are in English.

## Gotchas

- `web/dist/.gitkeep` must stay: the `//go:embed all:dist` pattern needs the folder to exist.
  This is why Vite runs with `emptyOutDir: false` and the Makefile cleans `web/dist` itself.
  Without a frontend build the binary serves a "not built" page.
- Hardware (NFC, GPIO, SPI, audio hat) is only on the Rpi: on a PC use development mode,
  `make fake-serial` and the `t <id>` console command.
- `btn_pins` and `btn_fn` must have the same length, otherwise `NewIoMgr` fails at startup.
- The Debian package installs the unit in `/usr/lib/systemd/system`; an old unit in
  `/etc/systemd/system/favolotto.service` overrides it (`postinst` warns about it).
  `/etc/favolotto/config.json` is a conffile: upgrades don't overwrite local changes.
- Don't commit build output (`bin/`, `/favolotto`, `web/dist/*`, `node_modules`), songs in `store/`
  or `.envrc` / `credentials.h`.
