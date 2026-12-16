package galileosky

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

var fixtureNames = []string{"spec_head", "spec_command", "made_up_record"}

// fixture loads testdata/<name>.hex.
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	return unhex(t, strings.TrimSpace(string(readTestdata(t, name+".hex"))))
}

// readTestdata skips the test when a sample is missing, because samples are not in the repository.
func readTestdata(t testing.TB, name string) []byte {
	t.Helper()
	b, err := fs.ReadFile(os.DirFS("testdata"), name)
	if errors.Is(err, fs.ErrNotExist) && strings.HasPrefix(name, "sample_") {
		t.Skipf("%s is not available", name)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fixtureJSON(t testing.TB, name string, v any) {
	t.Helper()
	if err := json.Unmarshal(readTestdata(t, name+".json"), v); err != nil {
		t.Fatal(err)
	}
}

func unhex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// frameWith wraps a hex body with header, length and CRC.
func frameWith(t testing.TB, body string) []byte {
	t.Helper()
	b := unhex(t, body)
	f := binary.LittleEndian.AppendUint16([]byte{headerPlain}, uint16(len(b)))
	f = append(f, b...)
	return binary.LittleEndian.AppendUint16(f, crc16(f))
}

func mustDecode(t testing.TB, frame []byte) *Packet {
	t.Helper()
	p, err := Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// recordWith decodes a frame with one record and returns its tags after the record number.
func recordWith(t testing.TB, body string) Record {
	t.Helper()
	p := mustDecode(t, frameWith(t, "100100"+body))
	if len(p.Records) != 1 || len(p.Unparsed) != 0 {
		t.Fatalf("records = %d, unparsed = %X", len(p.Records), p.Unparsed)
	}
	return Record{Tags: p.Records[0].Tags[1:]}
}
