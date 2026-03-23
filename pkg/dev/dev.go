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
	Init() error
	Close() error
	DigitalWrite(pin Pin, value bool) error
	DigitalRead(pin Pin) (bool, error)
	SPIWriteByte(value byte) error
	SPIWrite(data []byte) error
	DelayMs(ms int)
}
