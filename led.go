package favolotto

import (
	"context"
	"log"
	"time"

	"github.com/tommyblue/favolotto/internal/colors"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/host/v3/sysfs"
)

const (
	effectFrame = 30 * time.Millisecond // time between two frames of an effect
	effectSteps = 50                    // frames of an effect: 1.5 seconds
)

// effect is an animation, followed by a fixed color when it ends.
type effect struct {
	frames [][][]byte
	then   colors.Color
}

// effects maps the effect colors to their animation.
var effects = map[colors.Color]effect{
	colors.RainbowIn:  {colors.Rainbow(effectSteps, false), colors.Green}, // song started: playing
	colors.RainbowOut: {colors.Rainbow(effectSteps, true), colors.Black},  // song ended: off
	colors.BlueBreath: {colors.Breathe(colors.Blue, 2, effectSteps), colors.Blue},
	colors.WhiteWipe:  {colors.Wipe(colors.White, effectSteps), colors.Black},
}

type LED struct {
	conn spi.Conn
	ch   <-chan colors.Color
}

func NewLED(inCh <-chan colors.Color) *LED {
	return &LED{ch: inCh}
}

func (l *LED) Run(ctx context.Context) {
	// host.Init() is done by IoMgr
	// Open SPI0.0 (used by ReSpeaker HAT)
	spiPort, err := sysfs.NewSPI(0, 0)
	if err != nil {
		log.Fatalf("error opening SPI0: %v", err)
	}
	defer spiPort.Close()

	conn, err := spiPort.Connect(1*physic.MegaHertz, spi.Mode3, 8) // 1 MHz, Mode 3, 8-bit
	if err != nil {
		log.Fatalf("SPI connection error: %v", err)
	}

	l.conn = conn

	l.loop(ctx, l.updateLEDs)
	log.Println("LED context done")
}

// loop shows the colors received on the channel. Effects are animated
// frame by frame; a new color received meanwhile interrupts them.
func (l *LED) loop(ctx context.Context, show func([][]byte)) {
	var (
		cur    effect
		frame  int
		ticker *time.Ticker
		tick   <-chan time.Time // nil when no effect is running
	)
	stopEffect := func() {
		if ticker != nil {
			ticker.Stop()
			ticker, tick = nil, nil
		}
	}
	defer stopEffect()

	for {
		select {
		case <-ctx.Done():
			show(colors.Black.ToLeds())
			return
		case color := <-l.ch:
			stopEffect()
			e, ok := effects[color]
			if !ok {
				show(color.ToLeds())
				continue
			}
			cur, frame = e, 1
			show(e.frames[0])
			ticker = time.NewTicker(effectFrame)
			tick = ticker.C
		case <-tick:
			if frame < len(cur.frames) {
				show(cur.frames[frame])
				frame++
				continue
			}
			stopEffect()
			show(cur.then.ToLeds())
		}
	}
}

func (l *LED) updateLEDs(colors [][]byte) {
	startFrame := []byte{0x00, 0x00, 0x00, 0x00}
	endFrame := []byte{0xFF, 0xFF, 0xFF, 0xFF}

	var data []byte
	data = append(data, startFrame...)
	for _, color := range colors {
		data = append(data, color...)
	}
	data = append(data, endFrame...)

	if err := l.conn.Tx(data, nil); err != nil {
		log.Fatalf("error on SPI tx: %v", err)
	}
}
