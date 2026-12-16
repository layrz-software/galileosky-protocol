package galileosky

import (
	"bufio"
	"encoding/binary"
	"fmt"
)

const (
	headerPlain      = 0x01
	headerCompressed = 0x08

	prefixLen = 1 + 2
	crcLen    = 2

	unsentFlag = 0x8000
	lengthMask = 0x7FFF
)

// DefaultMaxFrame is the size of the longest frame the protocol can express.
const DefaultMaxFrame = prefixLen + lengthMask + crcLen

// Framer cuts a byte stream into frames. Use one per connection.
type Framer struct {
	maxFrame int
	badData  []byte
}

// NewFramer returns a Framer that rejects frames over maxFrame bytes, header and CRC included.
// A bufio.Scanner using it needs a buffer of at least maxFrame bytes.
func NewFramer(maxFrame int) *Framer { return &Framer{maxFrame: maxFrame} }

// SplitFunc returns the function that makes a bufio.Scanner produce frames ready for Decode.
func (f *Framer) SplitFunc() bufio.SplitFunc { return f.Split }

// BadData returns the bytes that caused the last framing error.
func (f *Framer) BadData() []byte { return f.badData }

// Split implements bufio.SplitFunc. It does not check the CRC; Decode does.
func (f *Framer) Split(data []byte, atEOF bool) (int, []byte, error) {
	if len(data) == 0 {
		return 0, nil, nil
	}
	if data[0] != headerPlain && data[0] != headerCompressed {
		return 0, nil, f.fail(data, fmt.Errorf("%w: 0x%02X", ErrBadHeader, data[0]))
	}
	if len(data) >= prefixLen {
		total := frameLen(data)
		if total == prefixLen+crcLen {
			return 0, nil, f.fail(data, fmt.Errorf("%w: empty body", ErrBadLength))
		}
		if total > f.maxFrame {
			return 0, nil, f.fail(data, fmt.Errorf("%w: %d bytes", ErrFrameTooLarge, total))
		}
		if len(data) >= total {
			return total, data[:total], nil
		}
	}
	if atEOF {
		return 0, nil, f.fail(data, ErrTruncated)
	}
	return 0, nil, nil
}

func (f *Framer) fail(data []byte, err error) error {
	f.badData = data
	return err
}

// frameLen is the size of the whole frame that starts in b.
func frameLen(b []byte) int {
	return prefixLen + int(binary.LittleEndian.Uint16(b[1:])&lengthMask) + crcLen
}

// checkFrame verifies the header, length and CRC of a whole frame.
func checkFrame(frame []byte) error {
	if len(frame) < prefixLen+crcLen {
		return fmt.Errorf("%w: %d bytes", ErrTruncated, len(frame))
	}
	if frame[0] != headerPlain && frame[0] != headerCompressed {
		return fmt.Errorf("%w: 0x%02X", ErrBadHeader, frame[0])
	}
	if n := frameLen(frame); n != len(frame) {
		return fmt.Errorf("%w: %d bytes, expected %d", ErrBadLength, len(frame), n)
	}
	end := len(frame) - crcLen
	if got, want := binary.LittleEndian.Uint16(frame[end:]), crc16(frame[:end]); got != want {
		return fmt.Errorf("%w: 0x%04X, expected 0x%04X", ErrBadCRC, got, want)
	}
	return nil
}

// crc16 is CRC-16/MODBUS. Frames carry it low byte first.
func crc16(data []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range data {
		crc ^= uint16(b)
		for range 8 {
			if crc&1 == 1 {
				crc = crc>>1 ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}
