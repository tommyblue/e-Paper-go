package epd2in13v4

import (
	"fmt"
	"time"

	"github.com/waveshareteam/epd-go/pkg/dev"
)

const (
	Width  = 122
	Height = 250
)

type Driver struct {
	hw          dev.Hardware
	busyTimeout time.Duration
}

func New(hw dev.Hardware) *Driver {
	return &Driver{
		hw:          hw,
		busyTimeout: 30 * time.Second,
	}
}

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

func widthBytes() int {
	if Width%8 == 0 {
		return Width / 8
	}
	return Width/8 + 1
}

func bufferSize() int {
	return widthBytes() * Height
}

func validateImage(image []byte) error {
	need := bufferSize()
	if len(image) < need {
		return fmt.Errorf("image too small: got %d, need %d", len(image), need)
	}
	return nil
}
