package epd2in13v4

import (
	"fmt"
	"time"

	"github.com/tommyblue/e-Paper-go/pkg/dev"
)

const (
	Width  = 122
	Height = 250
)

type Driver struct {
	hw          dev.Hardware
	busyTimeout time.Duration
}

// New builds a v4 panel driver bound to the provided hardware backend.
func New(hw dev.Hardware) *Driver {
	return &Driver{
		hw:          hw,
		busyTimeout: 30 * time.Second,
	}
}

// Init configures the panel for standard full refresh operations.
func (d *Driver) Init() error {
	if err := d.reset(); err != nil {
		return err
	}
	if err := d.readBusy(); err != nil {
		return err
	}
	if err := d.sendCommand(0x12); err != nil {
		return err
	}
	if err := d.readBusy(); err != nil {
		return err
	}

	if err := d.sendCommand(0x01); err != nil {
		return err
	}
	if err := d.sendDataBytes([]byte{0xF9, 0x00, 0x00}); err != nil {
		return err
	}

	if err := d.sendCommand(0x11); err != nil {
		return err
	}
	if err := d.sendData(0x03); err != nil {
		return err
	}

	if err := d.setWindows(0, 0, Width-1, Height-1); err != nil {
		return err
	}
	if err := d.setCursor(0, 0); err != nil {
		return err
	}

	if err := d.sendCommand(0x3C); err != nil {
		return err
	}
	if err := d.sendData(0x05); err != nil {
		return err
	}

	if err := d.sendCommand(0x21); err != nil {
		return err
	}
	if err := d.sendDataBytes([]byte{0x00, 0x80}); err != nil {
		return err
	}

	if err := d.sendCommand(0x18); err != nil {
		return err
	}
	if err := d.sendData(0x80); err != nil {
		return err
	}
	return d.readBusy()
}

// InitFast configures the panel for faster full refresh operations.
func (d *Driver) InitFast() error {
	if err := d.reset(); err != nil {
		return err
	}
	if err := d.sendCommand(0x12); err != nil {
		return err
	}
	if err := d.readBusy(); err != nil {
		return err
	}

	if err := d.sendCommand(0x18); err != nil {
		return err
	}
	if err := d.sendData(0x80); err != nil {
		return err
	}

	if err := d.sendCommand(0x11); err != nil {
		return err
	}
	if err := d.sendData(0x03); err != nil {
		return err
	}

	if err := d.setWindows(0, 0, Width-1, Height-1); err != nil {
		return err
	}
	if err := d.setCursor(0, 0); err != nil {
		return err
	}

	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0xB1); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	if err := d.readBusy(); err != nil {
		return err
	}

	if err := d.sendCommand(0x1A); err != nil {
		return err
	}
	if err := d.sendDataBytes([]byte{0x64, 0x00}); err != nil {
		return err
	}

	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0x91); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	return d.readBusy()
}

// Clear writes a full-white buffer to panel memory and refreshes the panel.
func (d *Driver) Clear() error {
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	for i := 0; i < bufferSize(); i++ {
		if err := d.sendData(0xFF); err != nil {
			return err
		}
	}
	return d.turnOnDisplay()
}

// ClearBlack writes a full-black buffer to panel memory and refreshes the panel.
func (d *Driver) ClearBlack() error {
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	for i := 0; i < bufferSize(); i++ {
		if err := d.sendData(0x00); err != nil {
			return err
		}
	}
	return d.turnOnDisplay()
}

// Display uploads a full framebuffer and performs a standard refresh.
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

// DisplayFast uploads a full framebuffer and performs a fast refresh.
func (d *Driver) DisplayFast(image []byte) error {
	if err := validateImage(image); err != nil {
		return err
	}
	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	return d.turnOnDisplayFast()
}

// DisplayBase writes old/new frame buffers used as baseline for partial updates.
func (d *Driver) DisplayBase(image []byte) error {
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

// DisplayPartial uploads a full framebuffer and performs a partial refresh.
func (d *Driver) DisplayPartial(image []byte) error {
	if err := validateImage(image); err != nil {
		return err
	}

	if err := d.hw.DigitalWrite(dev.PinRST, false); err != nil {
		return err
	}
	d.hw.DelayMs(1)
	if err := d.hw.DigitalWrite(dev.PinRST, true); err != nil {
		return err
	}

	if err := d.sendCommand(0x3C); err != nil {
		return err
	}
	if err := d.sendData(0x80); err != nil {
		return err
	}

	if err := d.sendCommand(0x01); err != nil {
		return err
	}
	if err := d.sendDataBytes([]byte{0xF9, 0x00, 0x00}); err != nil {
		return err
	}
	if err := d.sendCommand(0x11); err != nil {
		return err
	}
	if err := d.sendData(0x03); err != nil {
		return err
	}
	if err := d.setWindows(0, 0, Width-1, Height-1); err != nil {
		return err
	}
	if err := d.setCursor(0, 0); err != nil {
		return err
	}

	if err := d.sendCommand(0x24); err != nil {
		return err
	}
	if err := d.sendDataBytes(image); err != nil {
		return err
	}
	return d.turnOnDisplayPartial()
}

// Sleep puts the panel into deep sleep mode.
func (d *Driver) Sleep() error {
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
	d.hw.DelayMs(20)
	if err := d.hw.DigitalWrite(dev.PinRST, false); err != nil {
		return err
	}
	d.hw.DelayMs(2)
	if err := d.hw.DigitalWrite(dev.PinRST, true); err != nil {
		return err
	}
	d.hw.DelayMs(20)
	return nil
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
			d.hw.DelayMs(10)
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("busy wait timeout")
		}
		d.hw.DelayMs(10)
	}
}

// setWindows sets the active RAM window for subsequent writes.
func (d *Driver) setWindows(xStart, yStart, xEnd, yEnd int) error {
	if err := d.sendCommand(0x44); err != nil {
		return err
	}
	if err := d.sendData(byte((xStart >> 3) & 0xFF)); err != nil {
		return err
	}
	if err := d.sendData(byte((xEnd >> 3) & 0xFF)); err != nil {
		return err
	}

	if err := d.sendCommand(0x45); err != nil {
		return err
	}
	if err := d.sendData(byte(yStart & 0xFF)); err != nil {
		return err
	}
	if err := d.sendData(byte((yStart >> 8) & 0xFF)); err != nil {
		return err
	}
	if err := d.sendData(byte(yEnd & 0xFF)); err != nil {
		return err
	}
	if err := d.sendData(byte((yEnd >> 8) & 0xFF)); err != nil {
		return err
	}
	return nil
}

// setCursor sets the RAM cursor for subsequent writes.
func (d *Driver) setCursor(xStart, yStart int) error {
	if err := d.sendCommand(0x4E); err != nil {
		return err
	}
	if err := d.sendData(byte(xStart & 0xFF)); err != nil {
		return err
	}
	if err := d.sendCommand(0x4F); err != nil {
		return err
	}
	if err := d.sendData(byte(yStart & 0xFF)); err != nil {
		return err
	}
	if err := d.sendData(byte((yStart >> 8) & 0xFF)); err != nil {
		return err
	}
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

// turnOnDisplay starts a standard full refresh sequence and waits for completion.
func (d *Driver) turnOnDisplay() error {
	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0xF7); err != nil {
		return err
	}
	if err := d.sendCommand(0x20); err != nil {
		return err
	}
	return d.readBusy()
}

// turnOnDisplayFast starts a fast full refresh sequence and waits for completion.
func (d *Driver) turnOnDisplayFast() error {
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

// turnOnDisplayPartial starts a partial refresh sequence and waits for completion.
func (d *Driver) turnOnDisplayPartial() error {
	if err := d.sendCommand(0x22); err != nil {
		return err
	}
	if err := d.sendData(0xFF); err != nil {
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
