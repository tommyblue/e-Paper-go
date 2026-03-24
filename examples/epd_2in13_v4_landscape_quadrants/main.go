package main

import (
	"log"

	"github.com/tommyblue/e-Paper-go/pkg/dev/periphio"
	"github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v4"
	"github.com/tommyblue/e-Paper-go/pkg/paint"
)

const (
	landscapeWidth  = epd2in13v4.Height
	landscapeHeight = epd2in13v4.Width
)

var glyphs = map[rune][7]string{
	' ': {"00000", "00000", "00000", "00000", "00000", "00000", "00000"},
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "11100"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'B': {"11110", "10001", "11110", "10001", "10001", "10001", "11110"},
	'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "11110", "10000", "10000", "10000", "11111"},
	'F': {"11111", "10000", "11110", "10000", "10000", "10000", "10000"},
	'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01111"},
	'H': {"10001", "10001", "11111", "10001", "10001", "10001", "10001"},
	'I': {"11111", "00100", "00100", "00100", "00100", "00100", "11111"},
	'J': {"00001", "00001", "00001", "00001", "10001", "10001", "01110"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
	'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10001", "10101", "10101", "10101", "01010"},
	'X': {"10001", "01010", "00100", "00100", "00100", "01010", "10001"},
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
	'a': {"00000", "00000", "01110", "00001", "01111", "10001", "01111"},
	'b': {"10000", "10000", "10110", "11001", "10001", "10001", "11110"},
	'c': {"00000", "00000", "01110", "10001", "10000", "10001", "01110"},
	'd': {"00001", "00001", "01101", "10011", "10001", "10001", "01111"},
	'e': {"00000", "00000", "01110", "10001", "11111", "10000", "01110"},
	'f': {"00110", "01001", "01000", "11100", "01000", "01000", "01000"},
	'g': {"00000", "01111", "10001", "10001", "01111", "00001", "01110"},
	'h': {"10000", "10000", "10110", "11001", "10001", "10001", "10001"},
	'i': {"00100", "00000", "01100", "00100", "00100", "00100", "01110"},
	'j': {"00010", "00000", "00110", "00010", "00010", "10010", "01100"},
	'k': {"10000", "10000", "10010", "10100", "11000", "10100", "10010"},
	'l': {"01100", "00100", "00100", "00100", "00100", "00100", "01110"},
	'm': {"00000", "00000", "11010", "10101", "10101", "10101", "10101"},
	'n': {"00000", "00000", "10110", "11001", "10001", "10001", "10001"},
	'o': {"00000", "00000", "01110", "10001", "10001", "10001", "01110"},
	'p': {"00000", "11110", "10001", "10001", "11110", "10000", "10000"},
	'q': {"00000", "01101", "10011", "10001", "01111", "00001", "00001"},
	'r': {"00000", "00000", "10110", "11001", "10000", "10000", "10000"},
	's': {"00000", "00000", "01111", "10000", "01110", "00001", "11110"},
	't': {"01000", "01000", "11100", "01000", "01000", "01001", "00110"},
	'u': {"00000", "00000", "10001", "10001", "10001", "10011", "01101"},
	'v': {"00000", "00000", "10001", "10001", "10001", "01010", "00100"},
	'w': {"00000", "00000", "10001", "10001", "10101", "10101", "01010"},
	'x': {"00000", "00000", "10001", "01010", "00100", "01010", "10001"},
	'y': {"00000", "10001", "10001", "10001", "01111", "00001", "01110"},
	'z': {"00000", "00000", "11111", "00010", "00100", "01000", "11111"},
}

// main draws a landscape-oriented quadrant demo on the v4 panel.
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

// drawLayout draws the frame, split lines, and labels for each quadrant.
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

// drawRectLandscape draws an axis-aligned rectangle in landscape space.
func drawRectLandscape(fb *paint.Mono, x0, y0, x1, y1 int) {
	drawHLineLandscape(fb, x0, x1, y0)
	drawHLineLandscape(fb, x0, x1, y1)
	drawVLineLandscape(fb, x0, y0, y1)
	drawVLineLandscape(fb, x1, y0, y1)
}

// drawHLineLandscape draws a horizontal line in landscape space.
func drawHLineLandscape(fb *paint.Mono, x0, x1, y int) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		setLandscapePixel(fb, x, y, true)
	}
}

// drawVLineLandscape draws a vertical line in landscape space.
func drawVLineLandscape(fb *paint.Mono, x, y0, y1 int) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		setLandscapePixel(fb, x, y, true)
	}
}

// drawTextLandscape renders text using a 5x7 bitmap font.
func drawTextLandscape(fb *paint.Mono, x, y int, text string, scale int) {
	cx := x
	for _, r := range text {
		drawGlyphLandscape(fb, cx, y, r, scale)
		cx += 6*scale + scale
	}
}

// drawGlyphLandscape renders one glyph from the bitmap font.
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

// setLandscapePixel maps landscape coordinates to panel coordinates.
func setLandscapePixel(fb *paint.Mono, xL, yL int, black bool) {
	if xL < 0 || yL < 0 || xL >= landscapeWidth || yL >= landscapeHeight {
		return
	}
	// Rotate clockwise: landscape(x,y) -> panel(x,y)
	xPanel := yL
	yPanel := epd2in13v4.Height - 1 - xL
	fb.SetPixel(xPanel, yPanel, black)
}
