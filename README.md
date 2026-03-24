# Go Port for Waveshare e-Paper (RaspberryPi_JetsonNano)

This folder contains a native Go implementation of the Waveshare e-Paper stack in this repository.

Current status:
- Shared hardware abstraction (`pkg/dev`)
- Raspberry Pi hardware backend using `periph.io` (`pkg/dev/periphio`)
- Full driver port for `EPD_2in13_V2` (`pkg/epd/epd2in13v2`)
- Full driver port for `EPD_2in13_V4` (`pkg/epd/epd2in13v4`)
- Simple 1-bit framebuffer helper (`pkg/paint`)
- Runnable example (`examples/epd_2in13_v2`)
- Runnable example (`examples/epd_2in13_v4`)
- Runnable partial-refresh example (`examples/epd_2in13_v4_partial`)
- Runnable landscape quadrants example (`examples/epd_2in13_v4_landscape_quadrants`)

## Wiring (same as C library defaults)

- VCC -> 3.3V
- GND -> GND
- DIN -> GPIO10 (SPI0 MOSI)
- CLK -> GPIO11 (SPI0 SCLK)
- CS -> GPIO8 (SPI0 CE0)
- DC -> GPIO25
- RST -> GPIO17
- BUSY -> GPIO24

## Build and Run

```bash
cd go
go mod tidy
go run ./examples/epd_2in13_v2
go run ./examples/epd_2in13_v4
go run ./examples/epd_2in13_v4_partial
go run ./examples/epd_2in13_v4_landscape_quadrants
```

For Raspberry Pi hardware access, run with permissions that can access GPIO/SPI (often `sudo`):

```bash
cd go
sudo -E go run ./examples/epd_2in13_v2
sudo -E go run ./examples/epd_2in13_v4
sudo -E go run ./examples/epd_2in13_v4_partial
sudo -E go run ./examples/epd_2in13_v4_landscape_quadrants
```

## API Documentation

This project is documented with standard GoDoc comments and can be explored with:

```bash
go doc github.com/tommyblue/e-Paper-go/pkg/dev
go doc github.com/tommyblue/e-Paper-go/pkg/dev/periphio
go doc github.com/tommyblue/e-Paper-go/pkg/paint
go doc github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v2
go doc github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v4
```

You can also browse package docs locally:

```bash
godoc -http=:6060
# then open http://localhost:6060/pkg/github.com/tommyblue/e-Paper-go/
```

### Typical Usage (2.13in V4)

```go
package main

import (
	"log"

	"github.com/tommyblue/e-Paper-go/pkg/dev/periphio"
	"github.com/tommyblue/e-Paper-go/pkg/epd/epd2in13v4"
	"github.com/tommyblue/e-Paper-go/pkg/paint"
)

func main() {
	hw := periphio.New(periphio.DefaultConfig)
	if err := hw.Init(); err != nil {
		log.Fatal(err)
	}
	defer hw.Close()

	d := epd2in13v4.New(hw)
	if err := d.Init(); err != nil {
		log.Fatal(err)
	}

	fb := paint.NewMono(epd2in13v4.Width, epd2in13v4.Height, true)
	if err := d.Display(fb.Bytes()); err != nil {
		log.Fatal(err)
	}

	if err := d.Sleep(); err != nil {
		log.Fatal(err)
	}
}
```

## Porting Additional Panels

To add more panel drivers, mirror the pattern used by `pkg/epd/epd2in13v2`:
1. Copy command/data/init sequences from the corresponding C driver in `c/lib/e-Paper`.
2. Keep panel-specific constants/LUTs in the driver package.
3. Reuse `pkg/dev.Hardware` for SPI/GPIO/timing primitives.
4. Add an example under `examples/`.
