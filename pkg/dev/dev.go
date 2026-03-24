package dev

// Pin identifies one of the logical EPD control pins.
type Pin int

const (
	PinRST Pin = iota
	PinDC
	PinCS
	PinBUSY
	PinPWR
)

// Hardware exposes the platform-specific primitives used by panel drivers.
type Hardware interface {
	// Init configures the underlying GPIO/SPI resources.
	Init() error
	// Close releases hardware resources and powers down pins when possible.
	Close() error
	// DigitalWrite sets a logical pin to high (true) or low (false).
	DigitalWrite(pin Pin, value bool) error
	// DigitalRead reads the current logic level of a logical pin.
	DigitalRead(pin Pin) (bool, error)
	// SPIWriteByte writes one byte on the SPI bus.
	SPIWriteByte(value byte) error
	// SPIWrite writes a byte slice on the SPI bus.
	SPIWrite(data []byte) error
	// DelayMs blocks for the requested number of milliseconds.
	DelayMs(ms int)
}
