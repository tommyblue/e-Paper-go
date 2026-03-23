package main

import (
	"log"

	"github.com/waveshareteam/epd-go/pkg/dev/periphio"
	"github.com/waveshareteam/epd-go/pkg/epd/epd2in13v4"
	"github.com/waveshareteam/epd-go/pkg/paint"
)

const (
	landscapeWidth  = epd2in13v4.Height
	landscapeHeight = epd2in13v4.Width
)

var glyphs = map[rune][7]string{
	' ': {"00000", "00000", "00000", "00000", "00000", "00000", "00000"},
	'B': {"11110", "10001", "11110", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "11110", "10000", "10000", "10000", "11111"},
	'F': {"11111", "10000", "11110", "10000", "10000", "10000", "10000"},
	'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01111"},
	'H': {"10001", "10001", "11111", "10001", "10001", "10001", "10001"},
	'I': {"11111", "00100", "00100", "00100", "00100", "00100", "11111"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'X': {"10001", "01010", "00100", "00100", "00100", "01010", "10001"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00110", "01000", "10000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
}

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
	drawLayout(fb)

	if err := d.Display(fb.Bytes()); err != nil {
		log.Fatalf("display update failed: %v", err)
	}

	if err := d.Sleep(); err != nil {
		log.Fatalf("sleep failed: %v", err)
	}
}

func drawLayout(fb *paint.Mono) {
	midX := landscapeWidth / 2
	midY := landscapeHeight / 2

	drawRectLandscape(fb, 0, 0, landscapeWidth-1, landscapeHeight-1)
	drawVLineLandscape(fb, midX, 0, landscapeHeight-1)
	drawHLineLandscape(fb, 0, landscapeWidth-1, midY)

	drawTextLandscape(fb, 10, 12, "TOP LEFT", 2)
	drawTextLandscape(fb, midX+10, 12, "TOP RIGHT", 2)
	drawTextLandscape(fb, 10, midY+12, "BOTTOM LEFT", 2)
	drawTextLandscape(fb, midX+10, midY+12, "BOTTOM RIGHT", 2)

	drawTextLandscape(fb, 10, 34, "EXAMPLE 1", 1)
	drawTextLandscape(fb, midX+10, 34, "EXAMPLE 2", 1)
	drawTextLandscape(fb, 10, midY+34, "EXAMPLE 3", 1)
	drawTextLandscape(fb, midX+10, midY+34, "EXAMPLE 4", 1)
}

func drawRectLandscape(fb *paint.Mono, x0, y0, x1, y1 int) {
	drawHLineLandscape(fb, x0, x1, y0)
	drawHLineLandscape(fb, x0, x1, y1)
	drawVLineLandscape(fb, x0, y0, y1)
	drawVLineLandscape(fb, x1, y0, y1)
}

func drawHLineLandscape(fb *paint.Mono, x0, x1, y int) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		setLandscapePixel(fb, x, y, true)
	}
}

func drawVLineLandscape(fb *paint.Mono, x, y0, y1 int) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		setLandscapePixel(fb, x, y, true)
	}
}

func drawTextLandscape(fb *paint.Mono, x, y int, text string, scale int) {
	cx := x
	for _, r := range text {
		drawGlyphLandscape(fb, cx, y, r, scale)
		cx += 6*scale + scale
	}
}

func drawGlyphLandscape(fb *paint.Mono, x, y int, ch rune, scale int) {
	glyph, ok := glyphs[ch]
	if !ok {
		glyph = glyphs[' ']
	}
	for row := 0; row < 7; row++ {
		for col := 0; col < 5; col++ {
			if glyph[row][col] != '1' {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					setLandscapePixel(fb, x+col*scale+dx, y+row*scale+dy, true)
				}
			}
		}
	}
}

func setLandscapePixel(fb *paint.Mono, xL, yL int, black bool) {
	if xL < 0 || yL < 0 || xL >= landscapeWidth || yL >= landscapeHeight {
		return
	}
	// Rotate clockwise: landscape(x,y) -> panel(x,y)
	xPanel := yL
	yPanel := epd2in13v4.Height - 1 - xL
	fb.SetPixel(xPanel, yPanel, black)
}
