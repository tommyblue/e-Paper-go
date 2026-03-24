package main

import (
	"log"
	"time"

	"github.com/tommyblue/e-Paper-go/pkg/dev/periphio"
	"github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v4"
	"github.com/tommyblue/e-Paper-go/pkg/paint"
)

var digits = [10][5]string{
	{"111", "101", "101", "101", "111"}, // 0
	{"010", "110", "010", "010", "111"}, // 1
	{"111", "001", "111", "100", "111"}, // 2
	{"111", "001", "111", "001", "111"}, // 3
	{"101", "101", "111", "001", "001"}, // 4
	{"111", "100", "111", "001", "111"}, // 5
	{"111", "100", "111", "101", "111"}, // 6
	{"111", "001", "001", "001", "001"}, // 7
	{"111", "101", "111", "101", "111"}, // 8
	{"111", "101", "111", "001", "111"}, // 9
}

// main demonstrates baseline + repeated partial updates on the v4 panel.
func main() {
	hw := periphio.New(periphio.DefaultConfig)
	if err := hw.Init(); err != nil {
		log.Fatalf("hardware init failed: %v", err)
	}
	defer func() {
		if err := hw.Close(); err != nil {
			log.Printf("hardware close failed: %v", err)
		}
	}()

	d := epd2in13v4.New(hw)
	if err := d.Init(); err != nil {
		log.Fatalf("display init failed: %v", err)
	}

	fb := paint.NewMono(epd2in13v4.Width, epd2in13v4.Height, true)
	drawFrame(fb)
	drawLabel(fb, 10, 10)
	drawCounter(fb, 10, 24, 0)
	if err := d.DisplayBase(fb.Bytes()); err != nil {
		log.Fatalf("display base failed: %v", err)
	}

	for i := 1; i <= 20; i++ {
		clearCounterArea(fb, 10, 24)
		drawCounter(fb, 10, 24, i)
		drawProgress(fb, 10, 44, 100, i, 20)
		if err := d.DisplayPartial(fb.Bytes()); err != nil {
			log.Fatalf("partial update failed: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	if err := d.Sleep(); err != nil {
		log.Fatalf("sleep failed: %v", err)
	}
}

// drawFrame renders a simple border around the panel area.
func drawFrame(fb *paint.Mono) {
	for x := 2; x < epd2in13v4.Width-2; x++ {
		fb.SetPixel(x, 2, true)
		fb.SetPixel(x, epd2in13v4.Height-3, true)
	}
	for y := 2; y < epd2in13v4.Height-2; y++ {
		fb.SetPixel(2, y, true)
		fb.SetPixel(epd2in13v4.Width-3, y, true)
	}
}

// drawLabel draws a horizontal separator-like label line.
func drawLabel(fb *paint.Mono, x, y int) {
	for i := 0; i < 120; i++ {
		fb.SetPixel(x+i, y+8, true)
	}
}

// clearCounterArea clears the region used by the numeric counter.
func clearCounterArea(fb *paint.Mono, x, y int) {
	for yy := 0; yy < 18; yy++ {
		for xx := 0; xx < 40; xx++ {
			fb.SetPixel(x+xx, y+yy, false)
		}
	}
}

// drawCounter draws a two-digit counter at the given location.
func drawCounter(fb *paint.Mono, x, y, value int) {
	tens := (value / 10) % 10
	ones := value % 10
	drawDigit(fb, x, y, tens, 3)
	drawDigit(fb, x+16, y, ones, 3)
}

// drawDigit draws one scaled 3x5 bitmap digit.
func drawDigit(fb *paint.Mono, x, y, digit, scale int) {
	glyph := digits[digit]
	for row := 0; row < 5; row++ {
		for col := 0; col < 3; col++ {
			if glyph[row][col] != '1' {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					fb.SetPixel(x+col*scale+dx, y+row*scale+dy, true)
				}
			}
		}
	}
}

// drawProgress draws a boxed horizontal progress bar.
func drawProgress(fb *paint.Mono, x, y, width, value, max int) {
	for i := 0; i < width; i++ {
		fb.SetPixel(x+i, y, true)
		fb.SetPixel(x+i, y+8, true)
	}
	for i := 0; i <= 8; i++ {
		fb.SetPixel(x, y+i, true)
		fb.SetPixel(x+width-1, y+i, true)
	}
	fill := (width - 2) * value / max
	for i := 0; i < width-2; i++ {
		pixOn := i < fill
		for yy := 1; yy < 8; yy++ {
			fb.SetPixel(x+1+i, y+yy, pixOn)
		}
	}
}
