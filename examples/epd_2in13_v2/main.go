package main

import (
	"log"

	"github.com/tommyblue/e-Paper-go/pkg/dev/periphio"
	"github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v2"
	"github.com/tommyblue/e-Paper-go/pkg/paint"
)

// main shows a basic full-refresh workflow for the 2.13in v2 panel.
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

	d := epd2in13v2.New(hw)
	if err := d.Init(epd2in13v2.ModeFull); err != nil {
		log.Fatalf("display init failed: %v", err)
	}

	fb := paint.NewMono(epd2in13v2.Width, epd2in13v2.Height, true)
	for x := 4; x < epd2in13v2.Width-4; x++ {
		fb.SetPixel(x, 4, true)
		fb.SetPixel(x, epd2in13v2.Height-5, true)
	}
	for y := 4; y < epd2in13v2.Height-4; y++ {
		fb.SetPixel(4, y, true)
		fb.SetPixel(epd2in13v2.Width-5, y, true)
	}
	for i := 0; i < 100; i++ {
		fb.SetPixel(10+i, 20+i, true)
		fb.SetPixel(10+i, 120-i, true)
	}

	if err := d.Display(fb.Bytes()); err != nil {
		log.Fatalf("display update failed: %v", err)
	}

	if err := d.Sleep(); err != nil {
		log.Fatalf("sleep failed: %v", err)
	}
}
