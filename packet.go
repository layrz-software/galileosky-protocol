package galileosky

import (
	"fmt"
	"time"
)

// Kind tells what a packet carries.
type Kind int

const (
	// KindHead identifies the device when it connects; it has no records.
	KindHead Kind = iota
	// KindTelemetry carries records.
	KindTelemetry
	// KindCommand is a command or the reply to one.
	KindCommand
)

// String returns the name of the kind.
func (k Kind) String() string {
	switch k {
	case KindHead:
		return "head"
	case KindTelemetry:
		return "telemetry"
	case KindCommand:
		return "command"
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Packet is one decoded frame.
type Packet struct {
	// IMEI is empty when the frame has none. Devices usually send it only in their first packet.
	IMEI string
	// Unsent reports that the device still has stored records to send.
	Unsent bool
	// Head holds the identification and command tags before the first measurement.
	Head []Tag
	// Records are the measurements, in wire order.
	Records []Record
	// Unparsed is the end of the frame from the first unknown or truncated tag. It is empty when all was read.
	Unparsed []byte
}

// Record is one measurement of the device.
type Record struct {
	// Tags are the values in wire order.
	Tags []Tag
}

// Tag is one value with the number that says what it is.
type Tag struct {
	ID uint16
	// Extended marks the tags of the extended block, which have their own numbering.
	Extended bool
	// Value is the typed content.
	Value Value
}

// Command is a server command or the device's reply to one.
type Command struct {
	IMEI         string
	DeviceNumber uint16
	// Number is chosen by the server and repeated in the reply.
	Number uint32
	Text   string
	// Data is the optional binary part of a reply.
	Data []byte
}

// Kind tells what p carries.
func (p *Packet) Kind() Kind {
	if len(p.Records) > 0 {
		return KindTelemetry
	}
	if _, ok := p.Command(); ok {
		return KindCommand
	}
	return KindHead
}

// Command returns the command in p, if it is one.
func (p *Packet) Command() (Command, bool) {
	c := Command{IMEI: p.IMEI}
	found := false
	for _, t := range p.Head {
		if t.Extended {
			continue
		}
		switch v := t.Value.(type) {
		case Uint:
			switch t.ID {
			case tagDeviceNumber:
				c.DeviceNumber = uint16(v)
			case tagCommandNumber:
				c.Number, found = uint32(v), true
			}
		case Text:
			if t.ID == tagCommandText {
				c.Text, found = string(v), true
			}
		case Binary:
			c.Data = v
		}
	}
	return c, found && len(p.Records) == 0
}

// Tag returns the first tag of the main table with that id.
func (r Record) Tag(id uint16) (Tag, bool) {
	for _, t := range r.Tags {
		if t.ID == id && !t.Extended {
			return t, true
		}
	}
	return Tag{}, false
}

// Time returns when the device took the measurement, with milliseconds if it sends them.
func (r Record) Time() (time.Time, bool) {
	at, ok := value[Timestamp](r, tagTime)
	ms, _ := value[Milliseconds](r, tagMilliseconds)
	return at.Add(time.Duration(ms) * time.Millisecond), ok
}

// Position returns the location of the record. Check its Valid method before using it.
func (r Record) Position() (Position, bool) { return value[Position](r, tagPosition) }

// HDOP returns the horizontal dilution of precision. A cell tower fix has none.
func (r Record) HDOP() (float64, bool) {
	a, ok := value[Accuracy](r, tagAccuracy)
	if p, _ := r.Position(); !ok || p.Source == sourceCellular {
		return 0, false
	}
	return a.HDOP(), true
}

// UserData returns the user array of the record, as sent.
func (r Record) UserData() (UserData, bool) { return value[UserData](r, tagUserData) }

func value[V Value](r Record, id uint16) (V, bool) {
	t, _ := r.Tag(id)
	v, ok := t.Value.(V)
	return v, ok
}
