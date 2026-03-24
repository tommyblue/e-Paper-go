package epd2in13v2

import (
	"fmt"
	"time"

	"github.com/tommyblue/e-Paper-go/pkg/dev"
)

const (
	Width  = 122
	Height = 250
)

const (
	ModeFull uint8 = 0
	ModePart uint8 = 1
)

var lutFullUpdate = []byte{
	0x80, 0x60, 0x40, 0x00, 0x00, 0x00, 0x00,
	0x10, 0x60, 0x20, 0x00, 0x00, 0x00, 0x00,
	0x80, 0x60, 0x40, 0x00, 0x00, 0x00, 0x00,
	0x10, 0x60, 0x20, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x03, 0x03, 0x00, 0x00, 0x02,
	0x09, 0x09, 0x00, 0x00, 0x02,
	0x03, 0x03, 0x00, 0x00, 0x02,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x15, 0x41, 0xA8, 0x32, 0x30, 0x0A,
}

var lutPartialUpdate = []byte{
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x0A, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00,
	0x15, 0x41, 0xA8, 0x32, 0x30, 0x0A,
}

type Driver struct {
	hw          dev.Hardware
	busyTimeout time.Duration
}

// New builds a v2 panel driver bound to the provided hardware backend.
func New(hw dev.Hardware) *Driver {
	return &Driver{
		hw:          hw,
		busyTimeout: 30 * time.Second,
	}
}

// Init configures panel registers for full or partial refresh mode.
func (d *Driver) Init(mode uint8) error {
	if err := d.reset(); err != nil {
		return err
	}

	switch mode {
	case ModeFull:
		if err := d.readBusy(); err != nil {
			return err
		}
		if err := d.sendCommand(0x12); err != nil {
			return err
		}
		if err := d.readBusy(); err != nil {
			return err
		}

		seq := [][]byte{
			{0x74, 0x54},
			{0x7E, 0x3B},
			{0x01, 0xF9, 0x00, 0x00},
			{0x11, 0x01},
			{0x44, 0x00, 0x0F},
			{0x45, 0xF9, 0x00, 0x00, 0x00},
			{0x3C, 0x03},
			{0x2C, 0x55},
			{0x03, lutFullUpdate[70]},
			{0x04, lutFullUpdate[71], lutFullUpdate[72], lutFullUpdate[73]},
			{0x3A, lutFullUpdate[74]},
			{0x3B, lutFullUpdate[75]},
		}
		for _, cmd := range seq {
			if err := d.sendCommand(cmd[0]); err != nil {
				return err
			}
			if err := d.sendDataBytes(cmd[1:]); err != nil {
				return err
			}
		}

		if err := d.sendCommand(0x32); err != nil {
			return err
		}
		if err := d.sendDataBytes(lutFullUpdate[:70]); err != nil {
			return err
		}

		if err := d.sendCommand(0x4E); err != nil {
			return err
		}
		if err := d.sendData(0x00); err != nil {
			return err
		}
		if err := d.sendCommand(0x4F); err != nil {
			return err
		}
		if err := d.sendData(0xF9); err != nil {
			return err
		}
		if err := d.sendData(0x00); err != nil {
			return err
		}
		return d.readBusy()

	case ModePart:
		if err := d.sendCommand(0x2C); err != nil {
			return err
		}
		if err := d.sendData(0x26); err != nil {
			return err
		}
		if err := d.readBusy(); err != nil {
			return err
		}

		if err := d.sendCommand(0x32); err != nil {
			return err
		}
		if err := d.sendDataBytes(lutPartialUpdate[:70]); err != nil {
			return err
		}

		if err := d.sendCommand(0x37); err != nil {
			return err
		}
		if err := d.sendDataBytes([]byte{0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00}); err != nil {
			return err
		}

		if err := d.sendCommand(0x22); err != nil {
			return err
		}
		if err := d.sendData(0xC0); err != nil {
			return err
		}
		if err := d.sendCommand(0x20); err != nil {
			return err
		}
		if err := d.readBusy(); err != nil {
			return err
		}
		if err := d.sendCommand(0x3C); err != nil {
			return err
		}
		return d.sendData(0x01)
	default:
		return fmt.Errorf("invalid mode %d (expected ModeFull or ModePart)", mode)
	}
}

// Clear writes a full-white buffer to panel memory and refreshes the panel.
func (d *Driver) Clear() error {
	wb := widthBytes()
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	for y := 0; y < Height; y++ {
		for x := 0; x < wb; x++ {
			if err := d.sendData(0xFF); err != nil {
				return err
			}
		}
	}
	return d.turnOnDisplay()
}

// Display uploads a full framebuffer and performs a full refresh.
func (d *Driver) Display(image []byte) error {
	if err := validateImage(image); err != nil {
		return err
	}
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	return d.turnOnDisplay()
}

// DisplayPartBaseImage sets both old and new image buffers for partial updates.
func (d *Driver) DisplayPartBaseImage(image []byte) error {
	if err := validateImage(image); err != nil {
		return err
	}
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	if err := d.sendCommand(0x26); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	return d.turnOnDisplay()
}

// DisplayPart uploads a framebuffer and performs a partial refresh.
func (d *Driver) DisplayPart(image []byte) error {
	if err := validateImage(image); err != nil {
		return err
	}
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	return d.turnOnDisplayPart()
}

// Sleep puts the panel into deep sleep mode.
func (d *Driver) Sleep() error {
	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0xC3); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	if err := d.sendCommand(0x10); err != nil {
		return err
	}
	if err := d.sendData(0x01); err != nil {
		return err
	}
	d.hw.DelayMs(100)
	return nil
}

// reset toggles the reset pin to restart the controller.
func (d *Driver) reset() error {
	if err := d.hw.DigitalWrite(dev.PinRST, true); err != nil {
		return err
	}
	d.hw.DelayMs(200)
	if err := d.hw.DigitalWrite(dev.PinRST, false); err != nil {
		return err
	}
	d.hw.DelayMs(2)
	if err := d.hw.DigitalWrite(dev.PinRST, true); err != nil {
		return err
	}
	d.hw.DelayMs(200)
	return nil
}

// sendCommand transmits one command byte to the panel.
func (d *Driver) sendCommand(cmd byte) error {
	if err := d.hw.DigitalWrite(dev.PinDC, false); err != nil {
		return err
	}
	if err := d.hw.DigitalWrite(dev.PinCS, false); err != nil {
		return err
	}
	if err := d.hw.SPIWriteByte(cmd); err != nil {
		return err
	}
	return d.hw.DigitalWrite(dev.PinCS, true)
}

// sendData transmits one data byte to the panel.
func (d *Driver) sendData(data byte) error {
	if err := d.hw.DigitalWrite(dev.PinDC, true); err != nil {
		return err
	}
	if err := d.hw.DigitalWrite(dev.PinCS, false); err != nil {
		return err
	}
	if err := d.hw.SPIWriteByte(data); err != nil {
		return err
	}
	return d.hw.DigitalWrite(dev.PinCS, true)
}

// sendDataBytes transmits a data payload to the panel.
func (d *Driver) sendDataBytes(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if err := d.hw.DigitalWrite(dev.PinDC, true); err != nil {
		return err
	}
	if err := d.hw.DigitalWrite(dev.PinCS, false); err != nil {
		return err
	}
	if err := d.hw.SPIWrite(data); err != nil {
		return err
	}
	return d.hw.DigitalWrite(dev.PinCS, true)
}

// readBusy blocks until BUSY is released or timeout is reached.
func (d *Driver) readBusy() error {
	deadline := time.Now().Add(d.busyTimeout)
	for {
		busy, err := d.hw.DigitalRead(dev.PinBUSY)
		if err != nil {
			return err
		}
		if !busy {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("busy wait timeout")
		}
		d.hw.DelayMs(100)
	}
}

// turnOnDisplay starts a full-refresh sequence and waits for completion.
func (d *Driver) turnOnDisplay() error {
	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0xC7); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	return d.readBusy()
}

// turnOnDisplayPart starts a partial-refresh sequence and waits for completion.
func (d *Driver) turnOnDisplayPart() error {
	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0x0C); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	return d.readBusy()
}

// widthBytes returns the number of packed bytes in one panel row.
func widthBytes() int {
	if Width%8 == 0 {
		return Width / 8
	}
	return Width/8 + 1
}

// bufferSize returns the packed framebuffer size expected by this panel.
func bufferSize() int {
	return widthBytes() * Height
}

// validateImage checks whether an input framebuffer is large enough.
func validateImage(image []byte) error {
	need := bufferSize()
	if len(image) < need {
		return fmt.Errorf("image too small: got %d, need %d", len(image), need)
	}
	return nil
}
