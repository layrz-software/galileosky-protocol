package galileosky

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestAck(t *testing.T) {
	for name, want := range map[string][]byte{"spec_head": {0x02, 0x8F, 0x29}, "spec_compressed": {0x02, 0x59, 0x93}} {
		if got, err := Ack(fixture(t, name)); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: ack = %X, %v", name, got, err)
		}
	}
	damaged := fixture(t, "spec_head")
	damaged[5] ^= 0xFF
	if got, err := Ack(damaged); !errors.Is(err, ErrBadCRC) || got != nil {
		t.Errorf("damaged frame: ack = %X, %v", got, err)
	}
}

func TestCommandEncode(t *testing.T) {
	got, err := Command{IMEI: "868204005647838", Text: "status"}.Encode()
	if want := fixture(t, "spec_command"); err != nil || !bytes.Equal(got, want) {
		t.Errorf("got  %X, %v\nwant %X", got, err, want)
	}
	sent := Command{IMEI: "868204005647838", DeviceNumber: 50, Number: 7, Text: "Привет №1"}
	frame, err := sent.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if back, ok := mustDecode(t, frame).Command(); !ok || back.Text != sent.Text || back.Number != 7 || back.DeviceNumber != 50 {
		t.Errorf("round trip = %+v", back)
	}
}

func TestCommandEncodeErrors(t *testing.T) {
	const imei = "868204005647838"
	for name, c := range map[string]Command{
		"short imei":          {IMEI: "123", Text: "status"},
		"imei with letters":   {IMEI: "86820400564783A", Text: "status"},
		"text too long":       {IMEI: imei, Text: strings.Repeat("a", 256)},
		"not in windows-1251": {IMEI: imei, Text: "日本"},
		"binary data":         {IMEI: imei, Text: "status", Data: []byte{1}},
	} {
		if _, err := c.Encode(); !errors.Is(err, ErrInvalidCommand) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
