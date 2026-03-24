package periphio

import (
	"fmt"
	"time"

	"github.com/tommyblue/e-Paper-go/pkg/dev"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"
	"periph.io/x/host/v3"
)

// Config defines the Raspberry Pi pinout and SPI settings.
type Config struct {
	RSTPinBCM  int
	DCPinBCM   int
	CSPinBCM   int
	BUSYPinBCM int
	PWRPinBCM  int
	SPIBus     string
	SPIFreqHz  int64
}

// DefaultConfig matches the wiring used by the C library's DEV_Config.
var DefaultConfig = Config{
	RSTPinBCM:  17,
	DCPinBCM:   25,
	CSPinBCM:   8,
	BUSYPinBCM: 24,
	PWRPinBCM:  18,
	SPIBus:     "SPI0.0",
	SPIFreqHz:  10_000_000,
}

// Device is a periph.io-backed implementation of the dev.Hardware interface.
type Device struct {
	cfg  Config
	pins map[dev.Pin]gpio.PinIO
	port spi.PortCloser
	conn spi.Conn
}

// New creates a Device that can be initialized with Init.
func New(cfg Config) *Device {
	return &Device{cfg: cfg}
}

// Init initializes periph.io, configures pins, and opens SPI.
func (d *Device) Init() error {
	if _, err := host.Init(); err != nil {
		return fmt.Errorf("periph host init: %w", err)
	}

	d.pins = make(map[dev.Pin]gpio.PinIO, 5)
	pinMap := map[dev.Pin]int{
		dev.PinRST:  d.cfg.RSTPinBCM,
		dev.PinDC:   d.cfg.DCPinBCM,
		dev.PinCS:   d.cfg.CSPinBCM,
		dev.PinBUSY: d.cfg.BUSYPinBCM,
		dev.PinPWR:  d.cfg.PWRPinBCM,
	}

	for logical, bcm := range pinMap {
		name := fmt.Sprintf("GPIO%d", bcm)
		p := gpioreg.ByName(name)
		if p == nil {
			return fmt.Errorf("gpio not found: %s", name)
		}
		d.pins[logical] = p
	}

	if err := d.pins[dev.PinBUSY].In(gpio.PullNoChange, gpio.NoEdge); err != nil {
		return fmt.Errorf("set BUSY input: %w", err)
	}
	if err := d.pins[dev.PinRST].Out(gpio.High); err != nil {
		return fmt.Errorf("set RST output: %w", err)
	}
	if err := d.pins[dev.PinDC].Out(gpio.High); err != nil {
		return fmt.Errorf("set DC output: %w", err)
	}
	if err := d.pins[dev.PinCS].Out(gpio.High); err != nil {
		return fmt.Errorf("set CS output: %w", err)
	}
	if err := d.pins[dev.PinPWR].Out(gpio.High); err != nil {
		return fmt.Errorf("set PWR output: %w", err)
	}

	port, err := spireg.Open(d.cfg.SPIBus)
	if err != nil {
		return fmt.Errorf("open SPI %s: %w", d.cfg.SPIBus, err)
	}
	d.port = port

	conn, err := port.Connect(physic.Frequency(d.cfg.SPIFreqHz)*physic.Hertz, spi.Mode0, 8)
	if err != nil {
		_ = port.Close()
		return fmt.Errorf("connect SPI: %w", err)
	}
	d.conn = conn

	return nil
}

// Close powers down control pins and closes the SPI port.
func (d *Device) Close() error {
	_ = d.DigitalWrite(dev.PinCS, false)
	_ = d.DigitalWrite(dev.PinPWR, false)
	_ = d.DigitalWrite(dev.PinDC, false)
	_ = d.DigitalWrite(dev.PinRST, false)

	if d.port != nil {
		if err := d.port.Close(); err != nil {
			return fmt.Errorf("close SPI: %w", err)
		}
	}
	return nil
}

// DigitalWrite writes a logical level to one configured pin.
func (d *Device) DigitalWrite(pin dev.Pin, value bool) error {
	p, ok := d.pins[pin]
	if !ok {
		return fmt.Errorf("unknown pin: %d", pin)
	}
	level := gpio.Low
	if value {
		level = gpio.High
	}
	if err := p.Out(level); err != nil {
		return fmt.Errorf("gpio write pin %d: %w", pin, err)
	}
	return nil
}

// DigitalRead reads the current logical level from one configured pin.
func (d *Device) DigitalRead(pin dev.Pin) (bool, error) {
	p, ok := d.pins[pin]
	if !ok {
		return false, fmt.Errorf("unknown pin: %d", pin)
	}
	return p.Read() == gpio.High, nil
}

// SPIWriteByte writes one byte to the SPI connection.
func (d *Device) SPIWriteByte(value byte) error {
	return d.SPIWrite([]byte{value})
}

// SPIWrite writes a byte slice to the SPI connection.
func (d *Device) SPIWrite(data []byte) error {
	if d.conn == nil {
		return fmt.Errorf("spi not initialized")
	}
	if len(data) == 0 {
		return nil
	}
	if err := d.conn.Tx(data, nil); err != nil {
		return fmt.Errorf("spi write: %w", err)
	}
	return nil
}

// DelayMs sleeps for the requested amount of milliseconds.
func (d *Device) DelayMs(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}
