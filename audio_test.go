package favolotto

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tommyblue/favolotto/internal/colors"
)

// fakePlayer records nothing: the tests send the player events themselves.
type fakePlayer struct{}

func (fakePlayer) load(string, int) error { return nil }
func (fakePlayer) togglePause()           {}
func (fakePlayer) stop()                  {}
func (fakePlayer) setVolume(int)          {}
func (fakePlayer) close()                 {}

// TestAudioLEDs checks the LED shown for each state change, with the events
// sent by mpg123 (see onEvent): only one LED color per change.
func TestAudioLEDs(t *testing.T) {
	song := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(song, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	led := make(chan colors.Color, 16)
	a := &Audio{ledColor: led, player: fakePlayer{}, state: StateStopped, volume: 100}

	expect := func(step string, want ...colors.Color) {
		t.Helper()
		for _, w := range want {
			select {
			case got := <-led:
				if got != w {
					t.Fatalf("%s: LED %d, want %d", step, got, w)
				}
			default:
				t.Fatalf("%s: no LED color, want %d", step, w)
			}
		}
		select {
		case got := <-led:
			t.Fatalf("%s: unexpected LED %d", step, got)
		default:
		}
	}

	a.play(song)
	a.onEvent(evResumed) // "@P 2" after LOAD
	expect("play", colors.RainbowIn)

	a.onEvent(evPaused)
	expect("pause", colors.BlueBreath)
	a.onEvent(evResumed)
	expect("resume", colors.Green)

	a.onEvent(evFinished) // "@P 3"
	a.onEvent(evStopped)  // "@P 0" after the end
	expect("finished", colors.RainbowOut)
	if a.state != StateStopped {
		t.Fatalf("state %s after finished, want stopped", a.state)
	}

	a.play(song)
	a.onEvent(evResumed)
	expect("play again", colors.RainbowIn)
	a.control(Stop)
	a.onEvent(evStopped) // "@P 0" after STOP
	expect("stop", colors.WhiteWipe)

	a.control(Stop)
	expect("stop when stopped")
}
