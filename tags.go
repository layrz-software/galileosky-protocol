package galileosky

import (
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	tagHardwareVersion = 0x01
	tagFirmwareVersion = 0x02
	tagIMEI            = 0x03
	tagDeviceNumber    = 0x04
	tagArchiveRecord   = 0x10
	tagCurrentRecord   = 0x11
	tagTime            = 0x20
	tagMilliseconds    = 0x21
	tagPosition        = 0x30
	tagAccuracy        = 0x35
	tagRefrigeration   = 0x5B
	tagCommandNumber   = 0xE0
	tagCommandText     = 0xE1
	tagUserData        = 0xEA
	tagCommandData     = 0xEB
	tagExtendedBlock   = 0xFE

	variable = -1
)

// tagSpec describes a tag, or a run of tags with the same format.
type tagSpec struct {
	first, last uint16
	// size is in bytes; tags with a variable size are measured by tagSize.
	size int
	// name has a %d when the tags of the run are numbered, starting at base.
	name string
	base uint16
	// decode is nil when the content is delivered as Unknown.
	decode func(v []byte) Value
}

var mainTags = index([]tagSpec{
	{tagHardwareVersion, tagHardwareVersion, 1, "hardware_version", 0, decodeUint},
	{tagFirmwareVersion, tagFirmwareVersion, 1, "firmware_version", 0, decodeUint},
	{tagIMEI, tagIMEI, 15, "imei", 0, decodeText},
	{tagDeviceNumber, tagDeviceNumber, 2, "device_number", 0, decodeUint},
	{tagArchiveRecord, tagArchiveRecord, 2, "archive_record_number", 0, decodeUint},
	{tagCurrentRecord, tagCurrentRecord, 4, "current_record_number", 0, decodeUint},
	{tagTime, tagTime, 4, "time", 0, decodeTimestamp},
	{tagMilliseconds, tagMilliseconds, 2, "milliseconds", 0, decodeMilliseconds},
	{tagPosition, tagPosition, 9, "position", 0, decodePosition},
	{0x33, 0x33, 4, "motion", 0, decodeMotion},
	{0x34, 0x34, 2, "altitude", 0, decodeAltitude},
	{tagAccuracy, tagAccuracy, 1, "accuracy", 0, decodeAccuracy},
	{0x36, 0x36, 1, "pdop", 0, decodeDOP},
	{0x40, 0x40, 2, "status", 0, decodeStatus},
	{0x41, 0x41, 2, "supply_voltage", 0, decodeVoltage},
	{0x42, 0x42, 2, "battery_voltage", 0, decodeVoltage},
	{0x43, 0x43, 1, "device_temperature", 0, decodeTemperature},
	{0x44, 0x44, 4, "acceleration", 0, decodeAcceleration},
	{0x45, 0x45, 2, "outputs", 0, decodeBits},
	{0x46, 0x46, 2, "inputs", 0, decodeBits},
	{0x47, 0x47, 4, "eco_drive", 0, decodeEcoDrive},
	{0x48, 0x48, 2, "expanded_status", 0, decodeExpandedStatus},
	{0x49, 0x49, 1, "channel", 0, decodeChannel},
	{0x50, 0x57, 2, "analog_input_%d", 0, decodeAnalog},
	{0x58, 0x59, 2, "rs232_%d", 0, decodeUint},
	{0x5A, 0x5A, 4, "rep500", 0, decodeUint},
	{tagRefrigeration, tagRefrigeration, variable, "refrigeration", 0, nil},
	{0x5C, 0x5C, 68, "pressure_pro", 0, nil},
	{0x5D, 0x5D, 3, "dosimeter", 0, nil},
	{0x60, 0x62, 2, "fuel_sensor_%d", 0, decodeFuelSensor},
	{0x63, 0x6F, 3, "fuel_sensor_%d", 3, decodeFuelSensor},
	{0x70, 0x77, 2, "thermometer_%d", 0, decodeThermometer},
	{0x78, 0x7D, 2, "analog_input_%d", 8, decodeAnalog},
	{0x80, 0x87, 3, "humidity_sensor_%d", 0, decodeHumiditySensor},
	{0x88, 0x89, 1, "rs232_extended_%d", 0, decodeInt8},
	{0x8A, 0x8C, 1, "fuel_sensor_temperature_%d", 0, decodeTemperature},
	{0x90, 0x90, 4, "ibutton_1", 0, decodeIButton},
	{0xA0, 0xAF, 1, "can8bitr%d", 15, decodeRegister},
	{0xB0, 0xB9, 2, "can16bitr%d", 5, decodeRegister},
	{0xC0, 0xC0, 4, "can_fuel_consumed", 0, decodeFuelConsumed},
	{0xC1, 0xC1, 4, "can_engine", 0, decodeEngine},
	{0xC2, 0xC2, 4, "can_mileage", 0, decodeCANMileage},
	{0xC3, 0xC3, 4, "can_b1", 0, decodeUint},
	{0xC4, 0xD2, 1, "can8bitr%d", 0, decodeRegister},
	{0xD3, 0xD3, 4, "ibutton_2", 0, decodeIButton},
	{0xD4, 0xD4, 4, "mileage", 0, decodeMetres},
	{0xD5, 0xD5, 1, "ibutton_states", 0, decodeBits},
	{0xD6, 0xDA, 2, "can16bitr%d", 0, decodeRegister},
	{0xDB, 0xDF, 4, "can32bitr%d", 0, decodeRegister},
	{tagCommandNumber, tagCommandNumber, 4, "command_number", 0, decodeUint},
	{tagCommandText, tagCommandText, variable, "command_text", 0, decodeText},
	{0xE2, 0xE9, 4, "user_%d", 0, decodeUint},
	{tagUserData, tagUserData, variable, "user_data", 0, decodeUserData},
	{tagCommandData, tagCommandData, variable, "command_data", 0, decodeBinary},
	{0xF0, 0xF9, 4, "can32bitr%d", 5, decodeRegister},
	{tagExtendedBlock, tagExtendedBlock, variable, "extended_block", 0, nil},
})

var extendedTags = index([]tagSpec{
	{0x01, 0x20, 4, "modbus_%d", 0, decodeScaled},
	{0x21, 0x60, 4, "bluetooth_%d", 0, decodeUint},
	{0x61, 0x80, 4, "modbus_%d", 32, decodeScaled},
	{0x81, 0x81, 2, "cell_id", 0, decodeUint},
	{0x82, 0x82, 2, "cell_lac", 0, decodeUint},
	{0x83, 0x83, 2, "cell_mcc", 0, decodeUint},
	{0x84, 0x84, 2, "cell_mnc", 0, decodeUint},
	{0x85, 0x85, 1, "rssi", 0, decodeRSSI},
	{0x86, 0x8D, 4, "extended_thermometer_%d", 0, decodeExtendedThermometer},
	{0x8E, 0x8E, 4, "gps_satellites", 0, decodeSatellites},
	{0x8F, 0x8F, 4, "glonass_satellites", 0, decodeSatellites},
	{0x90, 0x90, 4, "beidou_satellites", 0, decodeSatellites},
	{0x91, 0x91, 4, "galileo_satellites", 0, decodeSatellites},
	{0x92, 0x92, 15, "sim_imsi", 0, decodeText},
	{0x93, 0x93, 1, "sim_slot", 0, decodeUint},
	{0x94, 0x94, 20, "sim_ccid", 0, decodeText},
	{0x95, 0x95, 4, "cell_id_32bit", 0, decodeUint},
	{0xA4, 0xA4, 1, "wifi_status", 0, decodeUint},
	{0xA5, 0xA5, 1, "wifi_error", 0, decodeUint},
	{0xA6, 0xA6, 1, "gsm_status", 0, decodeUint},
	{0xA7, 0xA7, 1, "network_registration", 0, decodeUint},
	{0xA8, 0xA8, 1, "gprs_status", 0, decodeUint},
	{0xA9, 0xA9, 4, "free_ram", 0, decodeUint},
	{0xAB, 0xAB, 12, "archive", 0, decodeArchive},
	{0xAC, 0xAC, 4, "last_record_number", 0, decodeUint},
	{0xAD, 0xAD, 6, "wifi_mac", 0, decodeMAC},
	{0xAE, 0xAE, 6, "ble_mac", 0, decodeMAC},
	{0xAF, 0xAF, 14, "self_test", 0, nil},
	{0xB0, 0xB0, 1, "mean_snr", 0, decodeUint},
	{0xB1, 0xB1, 1, "sd_status", 0, decodeUint},
	{0xB2, 0xB2, 1, "sd_error", 0, decodeUint},
	{0xB3, 0xB3, 12, "collector_archive", 0, nil},
	{0xB4, 0xB6, 6, "client_mac_%d", 1, decodeMAC},
	{0xD9, 0xFA, 3, "tire_%d", 0, decodeTire},
	{0xFC, 0xFC, 1, "report_reason", 0, decodeUint},
	{0xFD, 0xFE, 8, "ibutton64_%d", 1, decodeIButton},
})

func index(specs []tagSpec) map[uint16]tagSpec {
	m := map[uint16]tagSpec{}
	for _, s := range specs {
		for id := s.first; id <= s.last; id++ {
			m[id] = s
		}
	}
	return m
}

// Name returns what the tag is, such as "battery_voltage" or "fuel_sensor_3". Numbers are the manual's.
func (t Tag) Name() string {
	table, format := mainTags, "unknown_0x%02X"
	if t.Extended {
		table, format = extendedTags, "extended_0x%04X"
	}
	s, ok := table[t.ID]
	if !ok {
		return fmt.Sprintf(format, t.ID)
	}
	if strings.Contains(s.name, "%d") {
		return fmt.Sprintf(s.name, t.ID-s.first+s.base)
	}
	return s.name
}

// tagSize returns how many bytes before the value give its size, and that size. b starts after the id.
func tagSize(id byte, b []byte) (skip, size int, ok bool) {
	spec, ok := mainTags[uint16(id)]
	if !ok || spec.size != variable {
		return 0, spec.size, ok
	}
	switch id {
	case tagCommandText:
		size, ok = commandTextLen(b)
		return 1, size, ok
	case tagExtendedBlock:
		if len(b) < 2 {
			return 0, 0, false
		}
		return 2, int(binary.LittleEndian.Uint16(b)), true
	case tagRefrigeration:
		if len(b) < 3 {
			return 0, 0, false
		}
		return 0, refrigerationLen(binary.LittleEndian.Uint16(b[1:])), true
	}
	if len(b) < 1 {
		return 0, 0, false
	}
	return 1, int(b[0]), true
}

// commandTextLen finds the size of a command text in b, which starts at its length byte. Replies over 255
// bytes wrap that byte, so the text must end where the frame or a binary part does.
func commandTextLen(b []byte) (int, bool) {
	if len(b) == 0 {
		return 0, false
	}
	for n := int(b[0]); 1+n <= len(b); n += 256 {
		rest := b[1+n:]
		if len(rest) == 0 || len(rest) >= 2 && rest[0] == tagCommandData && len(rest) == 2+int(rest[1]) {
			return n, true
		}
	}
	return 0, false
}

// refrigerationLen adds the blocks announced by flags to the 7 fixed bytes: bits 1 to 3 are zones, 4 to 9
// sensors, and 10 to 14 errors, maintenance, operating hours, failed requests and engine speed.
func refrigerationLen(flags uint16) int {
	size := 7
	for bit, n := range [...]int{0, 10, 10, 10, 2, 2, 2, 2, 2, 2, 32, 20, 12, 2, 2} {
		if flags>>bit&1 == 1 {
			size += n
		}
	}
	return size
}
