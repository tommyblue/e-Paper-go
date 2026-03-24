package paint

// Mono is a 1-bit framebuffer where 1=white and 0=black.
type Mono struct {
	Width  int
	Height int
	buf    []byte
}

// NewMono allocates a 1-bit framebuffer for the provided dimensions.
func NewMono(width, height int, white bool) *Mono {
	wb := width / 8
	if width%8 != 0 {
		wb++
	}
	buf := make([]byte, wb*height)
	if white {
		for i := range buf {
			buf[i] = 0xFF
		}
	}
	return &Mono{Width: width, Height: height, buf: buf}
}

// Bytes returns the raw packed framebuffer bytes.
func (m *Mono) Bytes() []byte {
	return m.buf
}

// Fill sets all pixels to white when true, or black when false.
func (m *Mono) Fill(white bool) {
	fill := byte(0x00)
	if white {
		fill = 0xFF
	}
	for i := range m.buf {
		m.buf[i] = fill
	}
}

// SetPixel sets one pixel to black when true, or white when false.
func (m *Mono) SetPixel(x, y int, black bool) {
	if x < 0 || y < 0 || x >= m.Width || y >= m.Height {
		return
	}
	wb := m.Width / 8
	if m.Width%8 != 0 {
		wb++
	}
	offset := y*wb + x/8
	mask := byte(0x80 >> uint(x%8))
	if black {
		m.buf[offset] &^= mask
		return
	}
	m.buf[offset] |= mask
}
