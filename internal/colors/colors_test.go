package colors

import (
	"bytes"
	"testing"
)

func TestRainbow(t *testing.T) {
	const steps = 20
	in := Rainbow(steps, false)
	out := Rainbow(steps, true)

	if len(in) != steps || len(out) != steps {
		t.Fatalf("got %d and %d frames, want %d", len(in), len(out), steps)
	}
	for k := range in {
		if len(in[k]) != numLeds {
			t.Fatalf("frame %d: %d LEDs, want %d", k, len(in[k]), numLeds)
		}
		// RainbowOut is RainbowIn played backwards
		for i := range in[k] {
			if !bytes.Equal(in[k][i], out[steps-1-k][i]) {
				t.Fatalf("frame %d LED %d: in %v, reversed out %v", k, i, in[k][i], out[steps-1-k][i])
			}
		}
	}

	// fades in from off to full brightness
	for i, led := range in[0] {
		if !bytes.Equal(led[1:], []byte{0, 0, 0}) {
			t.Errorf("first frame LED %d is %v, want off", i, led)
		}
	}
	for i, led := range in[steps-1] {
		if max(led[1], led[2], led[3]) != 255 {
			t.Errorf("last frame LED %d is %v, want full brightness", i, led)
		}
	}

	// LEDs show different colors in the same frame
	mid := in[steps/2]
	if bytes.Equal(mid[0], mid[1]) || bytes.Equal(mid[1], mid[2]) {
		t.Errorf("LEDs with the same color: %v", mid)
	}
}

func TestHue(t *testing.T) {
	tests := []struct {
		h    float64
		want []byte // B, G, R
	}{
		{0, []byte{0, 0, 255}},
		{120, []byte{0, 255, 0}},
		{240, []byte{255, 0, 0}},
		{360 + 120, []byte{0, 255, 0}},
		{-120, []byte{255, 0, 0}},
	}
	for _, tt := range tests {
		if got := hue(tt.h, 1); !bytes.Equal(got[1:], tt.want) {
			t.Errorf("hue(%v) = %v, want %v", tt.h, got[1:], tt.want)
		}
	}
}

func TestBreathe(t *testing.T) {
	const steps = 40
	frames := Breathe(Blue, 2, steps)
	full := Blue.Bytes()

	if len(frames) != steps {
		t.Fatalf("got %d frames, want %d", len(frames), steps)
	}
	for _, k := range []int{0, steps - 1} {
		for i, led := range frames[k] {
			if !bytes.Equal(led, full) {
				t.Errorf("frame %d LED %d is %v, want full blue %v", k, i, led, full)
			}
		}
	}
	// dims at a quarter: the bottom of the first pulse
	if b := frames[(steps-1)/4][0][1]; b >= full[1]/2 {
		t.Errorf("blue at the bottom of the pulse is %d, want dimmed", b)
	}
}

func TestWipe(t *testing.T) {
	const steps = 31
	frames := Wipe(White, steps)

	if len(frames) != steps {
		t.Fatalf("got %d frames, want %d", len(frames), steps)
	}
	for i, led := range frames[0] {
		if !bytes.Equal(led, White.Bytes()) {
			t.Errorf("first frame LED %d is %v, want white", i, led)
		}
	}
	for i, led := range frames[steps-1] {
		if !bytes.Equal(led[1:], []byte{0, 0, 0}) {
			t.Errorf("last frame LED %d is %v, want off", i, led)
		}
	}
	// the LEDs switch off one at a time, the last one first
	off := func(led []byte) bool { return bytes.Equal(led[1:], []byte{0, 0, 0}) }
	mid := frames[steps/2]
	if !off(mid[2]) || off(mid[0]) {
		t.Errorf("middle frame %v: want the last LED off and the first on", mid)
	}
}
