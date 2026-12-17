package galileosky

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"net"
	"time"
)

// Decode decodes a whole frame, as a Framer returns it. The packet does not keep references to frame.
//
// A frame with a valid CRC never fails because of a tag: what this package cannot read is kept in
// Packet.Unparsed or as an Unknown value, so the frame can still be acknowledged.
func Decode(frame []byte) (*Packet, error) {
	if err := checkFrame(frame); err != nil {
		return nil, err
	}
	if frame[0] != headerPlain {
		return nil, fmt.Errorf("%w: header 0x%02X", ErrUnsupported, frame[0])
	}
	p := &Packet{Unsent: binary.LittleEndian.Uint16(frame[1:])&unsentFlag != 0}

	rest := bytes.Clone(frame[prefixLen : len(frame)-crcLen])
	tags := &p.Head
	var last byte
	for len(rest) > 0 {
		id := rest[0]
		decoded, n := decodeTag(rest)
		if n == 0 {
			p.Unparsed = rest
			break
		}
		if opensRecord(id, last, len(p.Records) > 0) {
			p.Records = append(p.Records, Record{})
			tags = &p.Records[len(p.Records)-1].Tags
		}
		if imei, ok := decoded[0].Value.(Text); ok && id == tagIMEI {
			p.IMEI = string(imei)
		}
		*tags = append(*tags, decoded...)
		last = id
		rest = rest[n:]
	}
	return p, nil
}

// opensRecord reports whether id starts a record. Tags ascend within a record, and the first measurement
// opens the first one.
func opensRecord(id, last byte, started bool) bool {
	switch id {
	case tagExtendedBlock:
		return false
	case tagHardwareVersion, tagFirmwareVersion, tagIMEI, tagDeviceNumber, tagCommandNumber, tagCommandText, tagCommandData:
		return started && id <= last
	}
	return !started || id <= last
}

// decodeTag decodes the tag at the start of b and returns how many bytes it takes, or 0 when it cannot
// be measured. An extended block gives all its tags.
func decodeTag(b []byte) ([]Tag, int) {
	id := b[0]
	skip, size, ok := tagSize(id, b[1:])
	end := 1 + skip + size
	if !ok || end > len(b) {
		return nil, 0
	}
	content := b[1+skip : end : end]
	if id == tagExtendedBlock {
		return decodeExtendedBlock(content), end
	}
	return []Tag{{ID: uint16(id), Value: decodeValue(mainTags[uint16(id)], content)}}, end
}

// decodeExtendedBlock decodes the tags of b. From the first one of unknown size, the rest is one Unknown.
func decodeExtendedBlock(b []byte) []Tag {
	if len(b) < 2 {
		return []Tag{{ID: tagExtendedBlock, Value: Unknown(b)}}
	}
	var tags []Tag
	for len(b) >= 2 {
		id := binary.LittleEndian.Uint16(b)
		spec, ok := extendedTags[id]
		if !ok || 2+spec.size > len(b) {
			return append(tags, Tag{ID: id, Extended: true, Value: Unknown(b[2:])})
		}
		tags = append(tags, Tag{ID: id, Extended: true, Value: decodeValue(spec, b[2:2+spec.size])})
		b = b[2+spec.size:]
	}
	if len(b) > 0 {
		tags = append(tags, Tag{ID: tagExtendedBlock, Value: Unknown(b)})
	}
	return tags
}

func decodeValue(spec tagSpec, v []byte) Value {
	if spec.decode == nil {
		return Unknown(v)
	}
	return spec.decode(v)
}

func decodeUint(v []byte) Value     { return Uint(uintLE(v)) }
func decodeInt8(v []byte) Value     { return Int(int8(v[0])) }
func decodeScaled(v []byte) Value   { return Scaled(float64(uintLE(v)) / 100) }
func decodeText(v []byte) Value     { return Text(decodeCP1251(v)) }
func decodeUserData(v []byte) Value { return UserData(v) }
func decodeBinary(v []byte) Value   { return Binary(v) }

func decodeTimestamp(v []byte) Value {
	return Timestamp{time.Unix(int64(uintLE(v)), 0).UTC()}
}

func decodeMilliseconds(v []byte) Value { return Milliseconds(uintLE(v)) }

func decodePosition(v []byte) Value {
	degrees := func(b []byte) float64 { return float64(int32(binary.LittleEndian.Uint32(b))) / 1e6 }
	return Position{Satellites: v[0] & 0x0F, Source: v[0] >> 4, Lat: degrees(v[1:]), Lon: degrees(v[5:])}
}

func decodeMotion(v []byte) Value {
	return Motion{Speed: float64(uintLE(v[:2])) / 10, Course: float64(uintLE(v[2:])) / 10}
}

func decodeAltitude(v []byte) Value       { return Altitude(int16(uintLE(v))) }
func decodeAccuracy(v []byte) Value       { return Accuracy(v[0]) }
func decodeDOP(v []byte) Value            { return DOP(float64(v[0]) / 10) }
func decodeStatus(v []byte) Value         { return Status(uintLE(v)) }
func decodeExpandedStatus(v []byte) Value { return ExpandedStatus(uintLE(v)) }
func decodeVoltage(v []byte) Value        { return Voltage(float64(uintLE(v)) / 1000) }
func decodeTemperature(v []byte) Value    { return Temperature(int8(v[0])) }
func decodeBits(v []byte) Value           { return Bits(uintLE(v)) }
func decodeAnalog(v []byte) Value         { return Analog(uintLE(v)) }
func decodeRegister(v []byte) Value       { return Register(uintLE(v)) }
func decodeIButton(v []byte) Value        { return IButton(uintLE(v)) }
func decodeRSSI(v []byte) Value           { return RSSI(int8(v[0])) }
func decodeMAC(v []byte) Value            { return MAC(net.HardwareAddr(v)) }
func decodeMetres(v []byte) Value         { return Metres(uintLE(v)) }

// decodeCANMileage counts in steps of 5 m.
func decodeCANMileage(v []byte) Value { return Metres(uintLE(v) * 5) }

// decodeFuelConsumed counts in steps of 0.5 l.
func decodeFuelConsumed(v []byte) Value { return Litres(float64(uintLE(v)) / 2) }

func decodeChannel(v []byte) Value { return Channel{Network: v[0] & 0x0F, Path: v[0] >> 4} }

// decodeAcceleration reads three 10-bit axes where 512 is 0 g and 186 steps are 1 g.
func decodeAcceleration(v []byte) Value {
	n := uintLE(v)
	axis := func(shift int) float64 { return (float64(n>>shift&0x3FF) - 512) / 186 }
	return Acceleration{X: axis(0), Y: axis(10), Z: axis(20)}
}

func decodeEcoDrive(v []byte) Value {
	g := func(b byte) float64 { return float64(b) / 100 }
	return EcoDrive{Acceleration: g(v[0]), Braking: g(v[1]), Cornering: g(v[2]), Bump: g(v[3])}
}

// decodeEngine reads fuel level in steps of 0.4 %, coolant in °C from -40 and engine speed in steps of 0.125 rpm.
func decodeEngine(v []byte) Value {
	return Engine{FuelLevel: float64(v[0]) * 4 / 10, Celsius: int(v[1]) - 40, RPM: float64(uintLE(v[2:])) / 8}
}

func decodeFuelSensor(v []byte) Value {
	s := FuelSensor{Level: binary.LittleEndian.Uint16(v)}
	if len(v) == 3 {
		s.Celsius, s.HasCelsius = int8(v[2]), true
	}
	return s
}

func decodeThermometer(v []byte) Value {
	return newThermometer(uint16(v[0]), float64(int8(v[1])))
}

func decodeExtendedThermometer(v []byte) Value {
	return newThermometer(binary.LittleEndian.Uint16(v), float64(int16(binary.LittleEndian.Uint16(v[2:])))/256)
}

// newThermometer knows that a disconnected sensor reports id 127 and -128 degrees.
func newThermometer(id uint16, celsius float64) Thermometer {
	return Thermometer{ID: id, Celsius: celsius, Connected: id != 127 || celsius != -128}
}

func decodeHumiditySensor(v []byte) Value {
	return HumiditySensor{ID: v[0], Celsius: int8(v[1]), Humidity: float64(v[2]) * 100 / math.MaxUint8}
}

func decodeTire(v []byte) Value {
	return Tire{PSI: v[0], Celsius: int8(v[1]), NoSignal: v[2]&1 != 0, LowBattery: v[2]&2 != 0, Reason: v[2] >> 2 & 7}
}

func decodeSatellites(v []byte) Value {
	return Satellites{Visible: v[0], Used: v[1], AverageSNR: v[2], MaxSNR: v[3]}
}

func decodeArchive(v []byte) Value {
	return Archive{
		Total:         binary.LittleEndian.Uint32(v),
		SentPrimary:   binary.LittleEndian.Uint32(v[4:]),
		SentSecondary: binary.LittleEndian.Uint32(v[8:]),
	}
}

// uintLE reads up to 8 bytes, low byte first.
func uintLE(v []byte) uint64 {
	var b [8]byte
	copy(b[:], v)
	return binary.LittleEndian.Uint64(b[:])
}
