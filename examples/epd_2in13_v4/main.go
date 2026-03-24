package main

import (
	"log"

	"github.com/tommyblue/e-Paper-go/pkg/dev/periphio"
	"github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v4"
	"github.com/tommyblue/e-Paper-go/pkg/paint"
)

// main shows a basic full-refresh workflow for the 2.13in v4 panel.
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
	for x := 2; x < epd2in13v4.Width-2; x++ {
		fb.SetPixel(x, 2, true)
		fb.SetPixel(x, epd2in13v4.Height-3, true)
	}
	for y := 2; y < epd2in13v4.Height-2; y++ {
		fb.SetPixel(2, y, true)
		fb.SetPixel(epd2in13v4.Width-3, y, true)
	}
	for i := 0; i < 90; i++ {
		fb.SetPixel(14+i, 20+i, true)
		fb.SetPixel(14+i, 130-i, true)
	}

	if err := d.Display(fb.Bytes()); err != nil {
		log.Fatalf("display update failed: %v", err)
	}

	if err := d.Sleep(); err != nil {
		log.Fatalf("sleep failed: %v", err)
	}
}
