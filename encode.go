package galileosky

import (
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	ackHeader      = 0x02
	imeiLen        = 15
	maxCommandText = 255
)

// Ack returns the answer that tells the device that frame arrived. It fails when frame is damaged.
func Ack(frame []byte) ([]byte, error) {
	if err := checkFrame(frame); err != nil {
		return nil, err
	}
	return append([]byte{ackHeader}, frame[len(frame)-crcLen:]...), nil
}

// Encode returns the frame that sends c to a device.
func (c Command) Encode() ([]byte, error) {
	if len(c.IMEI) != imeiLen || strings.Trim(c.IMEI, "0123456789") != "" {
		return nil, fmt.Errorf("%w: IMEI %q is not %d digits", ErrInvalidCommand, c.IMEI, imeiLen)
	}
	if len(c.Data) > 0 {
		return nil, fmt.Errorf("%w: only devices send binary data", ErrInvalidCommand)
	}
	text, err := encodeCP1251(c.Text)
	if err != nil {
		return nil, err
	}
	if len(text) > maxCommandText {
		return nil, fmt.Errorf("%w: text is %d bytes, the maximum is %d", ErrInvalidCommand, len(text), maxCommandText)
	}

	body := append([]byte{tagIMEI}, c.IMEI...)
	body = binary.LittleEndian.AppendUint16(append(body, tagDeviceNumber), c.DeviceNumber)
	body = binary.LittleEndian.AppendUint32(append(body, tagCommandNumber), c.Number)
	body = append(append(body, tagCommandText, byte(len(text))), text...)

	frame := binary.LittleEndian.AppendUint16([]byte{headerPlain}, uint16(len(body)))
	frame = append(frame, body...)
	return binary.LittleEndian.AppendUint16(frame, crc16(frame)), nil
}

// cp1251 holds the Windows-1251 characters 0x80 to 0xFF.
var cp1251 = []rune("ЂЃ‚ѓ„…†‡€‰Љ‹ЊЌЋЏ" +
	"ђ‘’“”•–—�™љ›њќћџ" +
	"\u00a0ЎўЈ¤Ґ¦§Ё©Є«¬\u00ad®Ї" +
	"°±Ііґµ¶·ё№є»јЅѕї" +
	"АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдежзийклмнопрстуфхцчшщъыьэюя")

func decodeCP1251(b []byte) string {
	var s strings.Builder
	for _, c := range b {
		if c < 0x80 {
			s.WriteByte(c)
		} else {
			s.WriteRune(cp1251[c-0x80])
		}
	}
	return s.String()
}

func encodeCP1251(s string) ([]byte, error) {
	out := make([]byte, 0, len(s))
next:
	for _, r := range s {
		if r < 0x80 {
			out = append(out, byte(r))
			continue
		}
		for i, c := range cp1251 {
			if c == r && r != '�' {
				out = append(out, byte(0x80+i))
				continue next
			}
		}
		return nil, fmt.Errorf("%w: %q is not in Windows-1251", ErrInvalidCommand, r)
	}
	return out, nil
}
