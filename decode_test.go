package galileosky

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDecodeValues(t *testing.T) {
	tests := []struct {
		name, body, tag string
		want            Value
	}{
		{"current record", "1178563412", "current_record_number", Uint(0x12345678)},
		{"time", "20E8030000", "time", Timestamp{time.Unix(1000, 0).UTC()}},
		{"position, spec", "3007C00E3203B8D72D05", "position", Position{Satellites: 7, Lat: 53.612224, Lon: 86.890424}},
		{"speed, spec", "335C004808", "motion", Motion{Speed: 9.2, Course: 212}},
		{"negative altitude", "34F6FF", "altitude", Altitude(-10)},
		{"accuracy", "3505", "accuracy", Accuracy(5)},
		{"pdop", "360C", "pdop", DOP(1.2)},
		{"supply", "41F131", "supply_voltage", Voltage(12.785)},
		{"battery", "423F0F", "battery_voltage", Voltage(3.903)},
		{"negative temperature", "43F6", "device_temperature", Temperature(-10)},
		{"outputs", "450F00", "outputs", Bits(15)},
		{"inputs", "460500", "inputs", Bits(5)},
		{"eco drive", "4764320A01", "eco_drive", EcoDrive{Acceleration: 1, Braking: 0.5, Cornering: 0.1, Bump: 0.01}},
		{"channel", "4923", "channel", Channel{Network: 3, Path: 2}},
		{"first analog input", "50E803", "analog_input_0", Analog(1000)},
		{"analog input after the gap", "78DC05", "analog_input_8", Analog(1500)},
		{"last analog input", "7D0200", "analog_input_13", Analog(2)},
		{"rs232", "590200", "rs232_1", Uint(2)},
		{"extended rs232", "88FF", "rs232_extended_0", Int(-1)},
		{"electricity meter", "5A01000000", "rep500", Uint(1)},
		{"fuel without temperature", "620100", "fuel_sensor_2", FuelSensor{Level: 1}},
		{"fuel with temperature", "630200F6", "fuel_sensor_3", FuelSensor{Level: 2, Celsius: -10, HasCelsius: true}},
		{"last fuel sensor", "6F030005", "fuel_sensor_15", FuelSensor{Level: 3, Celsius: 5, HasCelsius: true}},
		{"fuel temperature", "8C07", "fuel_sensor_temperature_2", Temperature(7)},
		{"thermometer, spec", "700110", "thermometer_0", Thermometer{ID: 1, Celsius: 16, Connected: true}},
		{"disconnected thermometer", "717F80", "thermometer_1", Thermometer{ID: 127, Celsius: -128}},
		{"humidity, spec", "80011020", "humidity_sensor_0", HumiditySensor{ID: 1, Celsius: 16, Humidity: 32.0 * 100 / 255}},
		{"ibutton", "9001000000", "ibutton_1", IButton(1)},
		{"second ibutton", "D302000000", "ibutton_2", IButton(2)},
		{"ibutton states, spec", "D505", "ibutton_states", Bits(5)},
		{"can a0", "C003000000", "can_fuel_consumed", Litres(1.5)},
		{"can a1, spec", "C1FA725025", "can_engine", Engine{FuelLevel: 100, Celsius: 74, RPM: 1194}},
		{"can b0", "C2E8030000", "can_mileage", Metres(5000)},
		{"can b1", "C307000000", "can_b1", Uint(7)},
		{"mileage", "D4DC050000", "mileage", Metres(1500)},
		{"can 8 bit, low", "C405", "can8bitr0", Register(5)},
		{"can 8 bit, high", "A001", "can8bitr15", Register(1)},
		{"can 8 bit, last", "AF02", "can8bitr30", Register(2)},
		{"can 16 bit, low", "DA0700", "can16bitr4", Register(7)},
		{"can 16 bit, high", "B00300", "can16bitr5", Register(3)},
		{"can 32 bit, low", "DF08000000", "can32bitr4", Register(8)},
		{"can 32 bit, high", "F90A000000", "can32bitr14", Register(10)},
		{"user tag", "E902000000", "user_7", Uint(2)},
		{"user data is not interpreted", "EA03010203", "user_data", UserData{1, 2, 3}},
		{"empty user data", "EA00", "user_data", UserData{}},
		{"known tag without decoding", "5D010203", "dosimeter", Unknown{1, 2, 3}},
		{"modbus", "FE06000100D2040000", "modbus_0", Scaled(12.34)},
		{"modbus after the gap", "FE0600610064000000", "modbus_32", Scaled(1)},
		{"bluetooth", "FE0600210007000000", "bluetooth_0", Uint(7)},
		{"cell id", "FE040081000100", "cell_id", Uint(1)},
		{"32-bit cell id", "FE0600950040E20100", "cell_id_32bit", Uint(123456)},
		{"rssi", "FE0300850099", "rssi", RSSI(-103)},
		{"extended thermometer, spec", "FE060086000600801A", "extended_thermometer_0", Thermometer{ID: 6, Celsius: 26.5, Connected: true}},
		{"disconnected extended thermometer, spec", "FE06008D007F000080", "extended_thermometer_7", Thermometer{ID: 127, Celsius: -128}},
		{"satellites", "FE060091000A051E33", "galileo_satellites", Satellites{Visible: 10, Used: 5, AverageSNR: 30, MaxSNR: 51}},
		{"imsi, spec", "FE11009200323530393938323037303239303531", "sim_imsi", Text("250998207029051")},
		{"mac, spec", "FE0800AD000080C25E265A", "wifi_mac", MAC(net.HardwareAddr{0, 0x80, 0xC2, 0x5E, 0x26, 0x5A})},
		{"archive, spec", "FE0E00AB002E3F0000023E0000DD040000", "archive", Archive{Total: 16174, SentPrimary: 15874, SentSecondary: 1245}},
		{"tire", "FE0500D9001EF60E", "tire_0", Tire{PSI: 30, Celsius: -10, LowBattery: true, Reason: 3}},
		{"report reason", "FE0300FC0001", "report_reason", Uint(1)},
		{"64-bit ibutton", "FE0A00FE000100000000000080", "ibutton64_2", IButton(1<<63 | 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := recordWith(t, tt.body).Tags
			if len(tags) != 1 {
				t.Fatalf("tags = %+v", tags)
			}
			if tags[0].Name() != tt.tag {
				t.Errorf("name = %q, want %q", tags[0].Name(), tt.tag)
			}
			if !reflect.DeepEqual(tags[0].Value, tt.want) {
				t.Errorf("value = %#v, want %#v", tags[0].Value, tt.want)
			}
		})
	}
}

// flespi converts a record to flespi's names and units, as a consumer of this package would.
func flespi(r Record) map[string]any {
	m := map[string]any{}
	analog := map[string]string{"can8bitr": "can.8bit.value.", "can16bitr": "can.16bit.value.", "can32bitr": "can.32bit.value."}
	plain := map[string]string{
		"archive_record_number": "record.seqnum", "altitude": "position.altitude", "supply_voltage": "external.powersource.voltage",
		"battery_voltage": "battery.voltage", "device_temperature": "device.temperature", "outputs": "dout", "inputs": "din",
		"rssi": "gsm.signal.dbm",
	}
	for _, tag := range r.Tags {
		name := tag.Name()
		if key, ok := plain[name]; ok {
			m[key] = tag.Value
			continue
		}
		switch v := tag.Value.(type) {
		case Timestamp:
			m["timestamp"] = v.Unix()
		case Position:
			m["position.satellites"], m["position.valid"] = v.Satellites, v.Valid()
			m["position.latitude"], m["position.longitude"] = v.Lat, v.Lon
		case Motion:
			m["position.speed"], m["position.direction"] = v.Speed, v.Course
		case Accuracy:
			m["position.hdop"] = v.HDOP()
		case IButton:
			m["ibutton.code."+strings.TrimPrefix(name, "ibutton_")] = fmt.Sprintf("%X", uint64(v))
		case Register:
			for prefix, key := range analog {
				if n, ok := strings.CutPrefix(name, prefix); ok {
					m[key+n] = v
				}
			}
		case Uint:
			m[fmt.Sprintf("user.data.value.%d", tag.ID-0xE2+1)] = v
		case UserData:
			m["user.data.hex"] = fmt.Sprintf("%X", []byte(v))
		default:
			m[name] = v
		}
	}
	return m
}

func TestDecodeMatchesFlespi(t *testing.T) {
	var want, got map[string]any
	fixtureJSON(t, "sample_record.flespi", &want)
	p := mustDecode(t, fixture(t, "sample_record"))
	if p.Kind() != KindTelemetry || p.Unsent || len(p.Records) != 1 || len(p.Unparsed) != 0 {
		t.Fatalf("packet = %+v", p)
	}
	b, err := json.Marshal(flespi(p.Records[0]))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

func TestDecodeAccelerationSpec(t *testing.T) {
	a, ok := recordWith(t, "44AF219815").Tags[0].Value.(Acceleration)
	if !ok {
		t.Fatal("not an acceleration")
	}
	for _, v := range [][2]float64{{a.X, 431}, {a.Y, 520}, {a.Z, 345}} {
		if want := (v[1] - 512) / 186; math.Abs(v[0]-want) > 1e-9 {
			t.Errorf("got %v, want %v", v[0], want)
		}
	}
}

func TestDecodeHead(t *testing.T) {
	p := mustDecode(t, fixture(t, "spec_head"))
	if p.Kind() != KindHead || p.IMEI != "861230043907626" || len(p.Records) != 0 {
		t.Fatalf("packet = %+v", p)
	}
	want := []Tag{
		{ID: 0x01, Value: Uint(0x9A)}, {ID: 0x02, Value: Uint(0x18)}, {ID: 0x03, Value: Text("861230043907626")},
		{ID: 0x04, Value: Uint(50)}, {ID: 0x0001, Extended: true, Value: Scaled(0)},
	}
	if !reflect.DeepEqual(p.Head, want) {
		t.Errorf("head = %+v", p.Head)
	}
}

func TestDecodeRecords(t *testing.T) {
	tests := []struct {
		name, body string
		inputs     []Bits
	}{
		{"by record number", "100100 460100 100200 460200", []Bits{1, 2}},
		{"by current record number", "1101000000 20E8030000 460100 1102000000 20E9030000 460200", []Bits{1, 2}},
		{"by time", "20E8030000 460100 20E9030000 460200", []Bits{1, 2}},
		{"after the identification", "03383631323330303433393037363236 043200 100100 460100 100200 460200", []Bits{1, 2}},
		{"after an unknown extended tag", "100100 460100 FE0600 850099 AA0001 100200 460200", []Bits{1, 2}},
		{"three numbers of one record", "100100 1101000000 20E8030000 460100", []Bits{1}},
		{"identification before each record", "043200 100100 460100 043200 100200 460200", []Bits{1, 2}},
		{"no record number nor time", "300000000000000000 00 460100", []Bits{1}},
		{"two extended blocks in one record", "100100 460100 FE0300 850099 FE0300 850099", []Bits{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustDecode(t, frameWith(t, tt.body))
			var got []Bits
			for _, r := range p.Records {
				tag, _ := r.Tag(0x46)
				got = append(got, tag.Value.(Bits))
			}
			if p.Kind() != KindTelemetry || !reflect.DeepEqual(got, tt.inputs) {
				t.Errorf("kind = %v, inputs = %v, want %v", p.Kind(), got, tt.inputs)
			}
		})
	}
}

func TestDecodeIdentificationPerRecord(t *testing.T) {
	imei := "03383631323330303433393037363236"
	p := mustDecode(t, frameWith(t, imei+" 100100 460100 "+imei+" 100200 460200"))
	if len(p.Records) != 2 || p.IMEI != "861230043907626" || len(p.Head) != 1 {
		t.Fatalf("records = %d, imei = %q, head = %+v", len(p.Records), p.IMEI, p.Head)
	}
	if _, ok := p.Records[1].Tag(tagIMEI); !ok {
		t.Errorf("the repeated identification is not in the second record: %+v", p.Records[1])
	}
}

func TestDecodeRecordAfterAnExtendedBlock(t *testing.T) {
	p := mustDecode(t, frameWith(t, "100100 FE0300850099 20E8030000 460100"))
	if len(p.Records) != 2 || len(p.Records[0].Tags) != 2 || len(p.Records[1].Tags) != 2 {
		t.Errorf("records = %+v", p.Records)
	}
}

func TestDecodeKeepsUnknownTags(t *testing.T) {
	tests := []struct{ name, tail, unparsed string }{
		{"unknown id", "FA0102", "fa0102"},
		{"truncated value", "41", "41"},
		{"user data without length", "EA", "ea"},
		{"truncated user data", "EA0501", "ea0501"},
		{"extended block without length", "FE", "fe"},
		{"truncated extended block", "FE0500", "fe0500"},
		{"truncated refrigeration", "5B01", "5b01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustDecode(t, frameWith(t, "100100 460300"+tt.tail))
			if tag, _ := p.Records[0].Tag(0x46); tag.Value != Bits(3) {
				t.Errorf("the tags before it were lost: %+v", p.Records)
			}
			if hex.EncodeToString(p.Unparsed) != tt.unparsed {
				t.Errorf("unparsed = %x, want %s", p.Unparsed, tt.unparsed)
			}
		})
	}
}

func TestDecodeKeepsUnknownExtendedTags(t *testing.T) {
	// The manual's example of SPN tags, whose length is not in the frame.
	block := "242702000000010000262701000000000 02B2701000000000000000000"
	tags := recordWith(t, "FE1D00"+block).Tags
	want := []Tag{{ID: 0x2724, Extended: true, Value: Unknown(unhex(t, block)[2:])}}
	if !reflect.DeepEqual(tags, want) || tags[0].Name() != "extended_0x2724" {
		t.Errorf("tags = %+v", tags)
	}
	tags = recordWith(t, "FE0400 850099 AA").Tags
	if len(tags) != 2 || tags[0].Value != RSSI(-103) || !reflect.DeepEqual(tags[1], Tag{ID: 0xFE, Value: Unknown{0xAA}}) {
		t.Errorf("half an id: tags = %+v", tags)
	}
}

func TestDecodeRefrigerationLength(t *testing.T) {
	for flags, extra := range map[string]int{
		"0000": 0, "0200": 10, "0E00": 30, "1000": 2, "F003": 12,
		"0004": 32, "0008": 20, "0010": 12, "0020": 2, "0040": 2, "FE7F": 110,
	} {
		tags := recordWith(t, "5B01"+flags+"00000000"+strings.Repeat("00", extra)+"D405000000").Tags
		if len(tags) != 2 || tags[1].Value != Metres(5) {
			t.Errorf("flags %s: the tag after it was misread: %+v", flags, tags)
		}
	}
}

func TestDecodeCommands(t *testing.T) {
	long := strings.Repeat("41", 300) // its length byte wraps to 0x2C
	tests := []struct {
		name  string
		frame []byte
		want  Command
	}{
		{"spec", fixture(t, "spec_command"), Command{IMEI: "868204005647838", Text: "status"}},
		{"windows-1251", frameWith(t, "043200 E001000000 E102CFF0"), Command{DeviceNumber: 50, Number: 1, Text: "Пр"}},
		{"longer than 255 bytes", frameWith(t, "E001000000 E12C"+long), Command{Number: 1, Text: strings.Repeat("A", 300)}},
		{"binary data", frameWith(t, "E001000000 E1026F6B EB03010203"), Command{Number: 1, Text: "ok", Data: []byte{1, 2, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustDecode(t, tt.frame)
			got, ok := p.Command()
			if !ok || p.Kind() != KindCommand || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("kind = %v, command = %+v", p.Kind(), got)
			}
		})
	}
	if _, ok := mustDecode(t, fixture(t, "spec_head")).Command(); ok {
		t.Error("a head packet is not a command")
	}
}

func TestDecodeErrors(t *testing.T) {
	good := frameWith(t, "100100")
	mutate := func(f func(b []byte) []byte) []byte { return f(append([]byte(nil), good...)) }
	tests := []struct {
		name  string
		frame []byte
		want  error
	}{
		{"empty", nil, ErrTruncated},
		{"shorter than a header", good[:4], ErrTruncated},
		{"missing byte", good[:len(good)-1], ErrBadLength},
		{"trailing byte", mutate(func(b []byte) []byte { return append(b, 0) }), ErrBadLength},
		{"damaged", mutate(func(b []byte) []byte { b[4] ^= 0xFF; return b }), ErrBadCRC},
		{"unknown header", mutate(func(b []byte) []byte { b[0] = 0x55; return b }), ErrBadHeader},
		{"compressed", fixture(t, "spec_compressed"), ErrUnsupported},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(tt.frame)
			if !errors.Is(err, tt.want) || !errors.Is(err, ErrBadData) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestDecodeUnsentFlag(t *testing.T) {
	f := frameWith(t, "100100")
	f[2] |= 0x80
	crc := crc16(f[:len(f)-2])
	f[len(f)-2], f[len(f)-1] = byte(crc), byte(crc>>8)
	if p := mustDecode(t, f); !p.Unsent || len(p.Records) != 1 {
		t.Errorf("packet = %+v", p)
	}
}

func TestDecodeOwnsItsMemory(t *testing.T) {
	f := frameWith(t, "100100 EA03010203")
	p := mustDecode(t, f)
	clear(f)
	if data, ok := p.Records[0].UserData(); !ok || !reflect.DeepEqual(data, UserData{1, 2, 3}) {
		t.Errorf("user data = %v", data)
	}
}

func TestRecordLookups(t *testing.T) {
	r := recordWith(t, "20E8030000 21F401 30200000000000000000 3505 EA00")
	if at, ok := r.Time(); !ok || !at.Equal(time.UnixMilli(1000500)) {
		t.Errorf("time = %v", at)
	}
	if pos, ok := r.Position(); !ok || !pos.Valid() || pos.Source != 2 {
		t.Errorf("position = %+v", pos)
	}
	if v, ok := r.HDOP(); ok {
		t.Errorf("hdop = %v for a cell tower fix", v)
	}
	if v, ok := recordWith(t, "30000000000000000000 3505").HDOP(); !ok || v != 0.5 {
		t.Errorf("hdop = %v", v)
	}
	empty := Record{}
	_, hasTime := empty.Time()
	_, hasPosition := empty.Position()
	_, hasData := empty.UserData()
	if hasTime || hasPosition || hasData {
		t.Error("an empty record has no values")
	}
}

func TestStatusFlags(t *testing.T) {
	s := recordWith(t, "4049B3").Tags[0].Value.(Status) // bits 0, 3, 6, 8, 9, 12, 13 and 15
	if !s.Has(StatusMoving) || !s.Has(StatusEngineOn|StatusAlarm) || s.Has(StatusShock) || s.GSMSignal() != 3 {
		t.Errorf("status = %v", s)
	}
	if got, want := s.String(), "moving|no_sim|gps_antenna_off|supply_out_of_range|engine_on|alarm gsm_signal=3"; got != want {
		t.Errorf("string = %q, want %q", got, want)
	}
	e := recordWith(t, "480600").Tags[0].Value.(ExpandedStatus)
	if !e.Has(ExpandedGPRS) || e.Has(ExpandedUSB) || e.String() != "gprs|gsm_jamming" {
		t.Errorf("expanded = %v", e)
	}
}

func TestDecodeRealDay(t *testing.T) {
	var day struct {
		Items []struct{ Dir, Hex string }
	}
	fixtureJSON(t, "sample_day", &day)
	var stream []byte
	for _, it := range day.Items {
		if it.Dir == "rx" && len(it.Hex) > 6 {
			stream = append(stream, unhex(t, it.Hex)...)
		}
	}
	frames, _, err := scanFrames(stream, DefaultMaxFrame)
	if err != nil || len(frames) != 871 {
		t.Fatalf("frames = %d, want 871: %v", len(frames), err)
	}
	records := 0
	for _, f := range frames {
		p := mustDecode(t, f)
		if len(p.Unparsed) != 0 {
			t.Errorf("unparsed = %X", p.Unparsed)
		}
		for _, r := range p.Records {
			records++
			if data, ok := r.UserData(); !ok || data[0] != 0x7F {
				t.Errorf("record without user data: %+v", r)
			}
		}
	}
	if records != 857 {
		t.Errorf("records = %d, want 857", records)
	}
}

// The frames are the ones in docs/test-report.md.
func TestDecodeReportFrames(t *testing.T) {
	for _, c := range []struct {
		name, frame string
		record      uint32
		supply      Voltage
		inputs      Bits
	}{
		{"sample", "019F001073092064BC216B300FB29E43FFD39519FC3300000000346501350641F131423F0F432B450F004600009000000000C546D300000000D62626DB3FE8CD00DCB58C1400DD00000000DEFFFFFF7FE200000000E300000000E400000000E500000000E600000000E700000000E800000000E900000000EA227F647B1E000010DEC00000000000FB4E216BABE2CD00E14F216B3FE8CD0011000130FE0300850098A53B", 2419, 12.785, 0},
		{"input 0 on", "01800001A00231033030303030303030303030303030300432001000002043B30600301000000000000000003300000000340000350041C82D42F80D432E450F004601009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008FE40F", 0, 11.720, 0b1},
		{"input 1 on", "01800001A0023103303030303030303030303030303030043200100000204FB30600301000000000000000003300000000340000350041F52C42F80D432E450F004603009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F2660", 0, 11.509, 0b11},
		{"input 0 off", "01800001A0023103303030303030303030303030303030043200100000208FB30600301000000000000000003300000000340000350041332B42F90D432D450F004602009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F6270", 0, 11.059, 0b10},
		{"input 1 off", "01800001A002310330303030303030303030303030303004320010000020ABB306003010000000000000000033000000003400003500418C2D42F90D432E450F004600009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F71C6", 0, 11.660, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := mustDecode(t, unhex(t, c.frame))
			if len(p.Records) != 1 || len(p.Unparsed) != 0 {
				t.Fatalf("records = %d, unparsed = %X", len(p.Records), p.Unparsed)
			}
			r := p.Records[0]
			number, _ := value[Uint](r, tagArchiveRecord)
			supply, _ := value[Voltage](r, 0x41)
			inputs, ok := value[Bits](r, 0x46)
			if uint32(number) != c.record || supply != c.supply || inputs != c.inputs || !ok {
				t.Errorf("record = %d, supply = %v, inputs = %v", number, supply, inputs)
			}
		})
	}
}
