package colors

import (
	"math"
	"slices"
)

type Color int

const (
	Red Color = iota
	Green
	Blue
	Brown
	Violet
	White
	Black

	// Effects: animations shown by the LED instead of a fixed color.
	RainbowIn  // rainbow running across the LEDs while fading in
	RainbowOut // RainbowIn played backwards: runs the other way and fades out
	BlueBreath // blue dimming and brightening twice, as breathing
	WhiteWipe  // white, switching off one LED at a time
)

// numLeds is the number of LEDs on the ReSpeaker 2-mic HAT.
const numLeds = 3

var Colors = map[Color][]byte{
	Red:    red,
	Green:  green,
	Blue:   blue,
	Brown:  brown,
	Violet: violet,
	White:  white,
	Black:  black,
}

// BGR version
var (
	red    = []byte{0xE0 | 10, 0, 0, 255}
	green  = []byte{0xE0 | 10, 0, 255, 0}
	blue   = []byte{0xE0 | 10, 255, 0, 0}
	brown  = []byte{0xE0 | 10, 0, 51, 102}
	violet = []byte{0xE0 | 10, 255, 51, 204}
	white  = []byte{0xE0 | 10, 255, 255, 255}
	black  = []byte{0xE0 | 31, 0, 0, 0}
)

func (c Color) Bytes() []byte {
	if color, ok := Colors[c]; ok {
		return color
	}
	return black
}

func (c Color) ToLeds() [][]byte {
	return ledBytes(c.Bytes()).leds()
}

// ledBytes are the bytes of one LED.
type ledBytes []byte

// leds returns b for every LED.
func (b ledBytes) leds() [][]byte {
	leds := make([][]byte, numLeds)
	for i := range leds {
		leds[i] = b
	}
	return leds
}

// Rainbow returns the frames of a rainbow running across the LEDs (two full
// turns of the color wheel) while fading in from off to full brightness.
// With reverse the same frames are returned backwards: the rainbow runs in
// the opposite direction and fades out to off.
func Rainbow(steps int, reverse bool) [][][]byte {
	frames := make([][][]byte, steps)
	for k := range frames {
		p := progress(k, steps)
		leds := make([][]byte, numLeds)
		for i := range leds {
			leds[i] = hue(p*720-float64(i)*360/numLeds, p)
		}
		frames[k] = leds
	}
	if reverse {
		for i, j := 0, len(frames)-1; i < j; i, j = i+1, j-1 {
			frames[i], frames[j] = frames[j], frames[i]
		}
	}
	return frames
}

// scaled returns the LED bytes of c with its color components scaled by v
// (0 to 1).
func (c Color) scaled(v float64) ledBytes {
	b := slices.Clone(c.Bytes())
	for i := 1; i < len(b); i++ {
		b[i] = byte(math.Round(float64(b[i]) * v))
	}
	return b
}

// progress returns how far frame k of steps is, from 0 to 1.
func progress(k, steps int) float64 {
	if steps < 2 {
		return 1
	}
	return float64(k) / float64(steps-1)
}

// Breathe returns the frames of c dimming down and back up pulses times,
// starting and ending at full brightness.
func Breathe(c Color, pulses, steps int) [][][]byte {
	const minV = 0.1 // brightness at the bottom of a pulse
	frames := make([][][]byte, steps)
	for k := range frames {
		dim := (1 - math.Cos(2*math.Pi*float64(pulses)*progress(k, steps))) / 2
		frames[k] = c.scaled(1 - (1-minV)*dim).leds()
	}
	return frames
}

// Wipe returns the frames of c switching off one LED at a time, from the
// last to the first, each fading out. The last frame is all off.
func Wipe(c Color, steps int) [][][]byte {
	frames := make([][][]byte, steps)
	for k := range frames {
		p := progress(k, steps)
		leds := make([][]byte, numLeds)
		for i := range leds {
			start := float64(numLeds-1-i) / numLeds // the last LED goes first
			v := min(max(1-(p-start)*numLeds, 0), 1)
			leds[i] = c.scaled(v)
		}
		frames[k] = leds
	}
	return frames
}

// hue returns the LED bytes (BGR) of the fully saturated color with hue h
// (degrees) and value v (0 to 1).
func hue(h, v float64) []byte {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	x := 1 - math.Abs(math.Mod(h/60, 2)-1)

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = 1, x, 0
	case h < 120:
		r, g, b = x, 1, 0
	case h < 180:
		r, g, b = 0, 1, x
	case h < 240:
		r, g, b = 0, x, 1
	case h < 300:
		r, g, b = x, 0, 1
	default:
		r, g, b = 1, 0, x
	}

	c := func(f float64) byte { return byte(math.Round(f * v * 255)) }
	return []byte{0xE0 | 10, c(b), c(g), c(r)}
}

// Uncomment after changing the bytes colors to RGB
// func (c Color) APA102Data() []byte {
// 	return []byte{0xE0 | 10, c.Bytes()[2], c.Bytes()[1], c.Bytes()[3]}
// }

// func (c Color) APA102DataWithBrightness(brightness byte) []byte {
// 	return []byte{0xE0 | brightness, c.Bytes()[2], c.Bytes()[1], c.Bytes()[3]}
// }

// func (c Color) APA102DataWithBrightnessAndColor(brightness byte, color []byte) []byte {
// 	return []byte{0xE0 | brightness, color[2], color[1], color[3]}
// }
