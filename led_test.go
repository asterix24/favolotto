package favolotto

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/tommyblue/favolotto/internal/colors"
)

// ledRecorder collects the frames shown by LED.loop.
type ledRecorder struct {
	mu     sync.Mutex
	frames [][][]byte
}

func (r *ledRecorder) show(leds [][]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frames = append(r.frames, leds)
}

func (r *ledRecorder) last() ([][]byte, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.frames) == 0 {
		return nil, 0
	}
	return r.frames[len(r.frames)-1], len(r.frames)
}

func sameLeds(a, b [][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

// waitLeds waits until the last frame shown is want.
func waitLeds(t *testing.T, r *ledRecorder, want [][]byte) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got, n := r.last(); sameLeds(got, want) {
			return n
		}
		time.Sleep(10 * time.Millisecond)
	}
	got, _ := r.last()
	t.Fatalf("LEDs show %v, want %v", got, want)
	return 0
}

func TestLEDEffects(t *testing.T) {
	ch := make(chan colors.Color)
	rec := &ledRecorder{}
	l := NewLED(ch)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		l.loop(ctx, rec.show)
		close(done)
	}()

	// a fixed color is shown at once
	ch <- colors.Blue
	waitLeds(t, rec, colors.Blue.ToLeds())

	// the effect plays all its frames, then shows its final color
	ch <- colors.RainbowIn
	n := waitLeds(t, rec, colors.Green.ToLeds())
	if want := 1 + effectSteps + 1; n != want {
		t.Errorf("%d frames shown, want %d", n, want)
	}

	// a new color interrupts a running effect
	ch <- colors.RainbowOut
	ch <- colors.Red
	waitLeds(t, rec, colors.Red.ToLeds())
	time.Sleep(3 * effectFrame)
	if got, _ := rec.last(); !sameLeds(got, colors.Red.ToLeds()) {
		t.Errorf("interrupted effect still running: LEDs show %v", got)
	}

	// switched off when done
	cancel()
	<-done
	if got, _ := rec.last(); !sameLeds(got, colors.Black.ToLeds()) {
		t.Errorf("LEDs show %v after stop, want off", got)
	}
}
