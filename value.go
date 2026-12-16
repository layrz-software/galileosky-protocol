package galileosky

import (
	"fmt"
	"net"
	"strings"
	"time"
)

const sourceCellular = 2

// Value is the typed content of a Tag. Only the types of this file implement it.
type Value interface {
	isValue()
}

// Unknown is the raw content of a tag that this package does not interpret.
type Unknown []byte

// UserData is the user array as sent. The script loaded in the device decides what it means.
type UserData []byte

// Binary is the binary part of a command reply.
type Binary []byte

// Text is a string.
type Text string

// Uint is a plain number: a counter, an identifier or a code of the manual.
type Uint uint32

// Int is a plain signed number.
type Int int32

// Scaled is a number that the device sends multiplied by 100.
type Scaled float64

// Timestamp is a moment in UTC, in whole seconds.
type Timestamp struct{ time.Time }

// Milliseconds completes a Timestamp.
type Milliseconds uint16

// Position is a location.
type Position struct {
	Lat, Lon   float64
	Satellites uint8
	// Source is 0 for a satellite fix and 2 for a cell tower one. Any other value is an invalid fix.
	Source uint8
}

// Valid reports whether the device trusts the location.
func (p Position) Valid() bool { return p.Source == 0 || p.Source == sourceCellular }

// Motion is a speed in km/h and a course in degrees.
type Motion struct{ Speed, Course float64 }

// Altitude is in metres.
type Altitude int16

// Accuracy is the raw precision of the location. It is ten times the HDOP in a satellite fix and an
// error radius in a cell tower one. Record.HDOP tells them apart.
type Accuracy uint8

// HDOP is the dilution of precision of a satellite fix.
func (a Accuracy) HDOP() float64 { return float64(a) / 10 }

// DOP is a dilution of precision.
type DOP float64

// Voltage is in volts.
type Voltage float64

// Temperature is in degrees Celsius.
type Temperature float64

// Metres is a distance travelled.
type Metres uint64

// Litres is a volume.
type Litres float64

// Acceleration is in g.
type Acceleration struct{ X, Y, Z float64 }

// EcoDrive holds the peaks of a driving event, in g.
type EcoDrive struct{ Acceleration, Braking, Cornering, Bump float64 }

// Bits is a set of inputs, outputs or keys.
type Bits uint16

// On reports whether line i, starting at 0, is set.
func (b Bits) On(i int) bool { return i >= 0 && b>>i&1 == 1 }

// String returns the number and its bits, line 0 last.
func (b Bits) String() string { return fmt.Sprintf("%d (0b%b)", uint16(b), uint16(b)) }

// Analog is an analog input: millivolts, pulses or hertz, as configured in the device.
type Analog uint16

// Register is a CAN register. Each installation decides what it carries.
type Register uint32

// Engine is what the CAN bus says about the engine: fuel percentage, degrees Celsius and revolutions.
type Engine struct {
	FuelLevel float64
	Celsius   int
	RPM       float64
}

// FuelSensor is a level sensor on RS485. Level has no unit.
type FuelSensor struct {
	Level      uint16
	Celsius    int8
	HasCelsius bool
}

// Thermometer is a temperature sensor.
type Thermometer struct {
	ID        uint16
	Celsius   float64
	Connected bool
}

// HumiditySensor is a temperature and humidity sensor. Humidity is a percentage.
type HumiditySensor struct {
	ID       uint8
	Celsius  int8
	Humidity float64
}

// Tire is a tire pressure sensor. Reason is the manual's code of why it reported.
type Tire struct {
	PSI        uint8
	Celsius    int8
	NoSignal   bool
	LowBattery bool
	Reason     uint8
}

// IButton is the code of a key.
type IButton uint64

// String returns the code in hexadecimal.
func (b IButton) String() string { return fmt.Sprintf("%X", uint64(b)) }

// RSSI is a signal strength in dBm.
type RSSI int8

// Satellites describes one satellite system.
type Satellites struct{ Visible, Used, AverageSNR, MaxSNR uint8 }

// MAC is a hardware address.
type MAC net.HardwareAddr

// String returns the address with colons.
func (m MAC) String() string { return net.HardwareAddr(m).String() }

// Archive counts the records stored in the device.
type Archive struct{ Total, SentPrimary, SentSecondary uint32 }

// Channel is how the packet was sent.
type Channel struct {
	// Network is 1 for GSM, 2 for Wi-Fi and 3 for BLE.
	Network uint8
	// Path is 1 for the server and 2 for a hub.
	Path uint8
}

// Status is the device status bitmask.
type Status uint16

// Bits of Status. Bit 11 depends on the device model and bits 12 and 13 are the GSM signal.
const (
	StatusMoving Status = 1 << iota
	StatusTilted
	StatusIButton
	StatusNoSIM
	StatusInsideGeofence
	StatusBatteryLow
	StatusGPSAntennaOff
	StatusBusSupplyOutOfRange
	StatusSupplyOutOfRange
	StatusEngineOn
	StatusShock
	StatusGPSModule
	_
	_
	StatusAlarmMode
	StatusAlarm
)

var statusNames = []string{
	"moving", "tilted", "ibutton", "no_sim", "inside_geofence", "battery_low", "gps_antenna_off",
	"bus_supply_out_of_range", "supply_out_of_range", "engine_on", "shock", "gps_module", "", "", "alarm_mode", "alarm",
}

// Has reports whether all the bits of f are set.
func (s Status) Has(f Status) bool { return s&f == f }

// GSMSignal goes from 0 to 3.
func (s Status) GSMSignal() int { return int(s >> 12 & 3) }

// String lists the active bits.
func (s Status) String() string {
	return strings.TrimSpace(fmt.Sprintf("%s gsm_signal=%d", activeBits(uint16(s), statusNames), s.GSMSignal()))
}

// ExpandedStatus is the expanded status bitmask.
type ExpandedStatus uint16

// Bits of ExpandedStatus.
const (
	ExpandedPrimaryServer ExpandedStatus = 1 << iota
	ExpandedGPRS
	ExpandedGSMJamming
	ExpandedSecondaryServer
	ExpandedGPSJamming
	ExpandedUSB
	ExpandedSDCard
)

var expandedNames = []string{"primary_server", "gprs", "gsm_jamming", "secondary_server", "gps_jamming", "usb", "sd_card"}

// Has reports whether all the bits of f are set.
func (s ExpandedStatus) Has(f ExpandedStatus) bool { return s&f == f }

// String lists the active bits.
func (s ExpandedStatus) String() string { return activeBits(uint16(s), expandedNames) }

func activeBits(n uint16, names []string) string {
	var active []string
	for i, name := range names {
		if name != "" && n>>i&1 == 1 {
			active = append(active, name)
		}
	}
	return strings.Join(active, "|")
}

func (Unknown) isValue()        {}
func (UserData) isValue()       {}
func (Binary) isValue()         {}
func (Text) isValue()           {}
func (Uint) isValue()           {}
func (Int) isValue()            {}
func (Scaled) isValue()         {}
func (Timestamp) isValue()      {}
func (Milliseconds) isValue()   {}
func (Position) isValue()       {}
func (Motion) isValue()         {}
func (Altitude) isValue()       {}
func (Accuracy) isValue()       {}
func (DOP) isValue()            {}
func (Voltage) isValue()        {}
func (Temperature) isValue()    {}
func (Metres) isValue()         {}
func (Litres) isValue()         {}
func (Acceleration) isValue()   {}
func (EcoDrive) isValue()       {}
func (Bits) isValue()           {}
func (Analog) isValue()         {}
func (Register) isValue()       {}
func (Engine) isValue()         {}
func (FuelSensor) isValue()     {}
func (Thermometer) isValue()    {}
func (HumiditySensor) isValue() {}
func (Tire) isValue()           {}
func (IButton) isValue()        {}
func (RSSI) isValue()           {}
func (Satellites) isValue()     {}
func (MAC) isValue()            {}
func (Archive) isValue()        {}
func (Channel) isValue()        {}
func (Status) isValue()         {}
func (ExpandedStatus) isValue() {}
