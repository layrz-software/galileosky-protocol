package galileosky

import (
	"encoding/hex"
	"testing"
)

// FuzzDecode wraps every body with a valid length and CRC, so it reaches the tag decoder.
func FuzzDecode(f *testing.F) {
	for _, name := range fixtureNames {
		b := fixture(f, name)
		f.Add(b[prefixLen : len(b)-crcLen])
	}
	for _, b := range [][]byte{{}, {0xE1, 5}, {0x10, 1, 0, 0xEA, 2, 0x7F}, {0x5B, 1, 0xFE, 0x7F}} {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > lengthMask {
			return
		}
		p := mustDecode(t, frameWith(t, hex.EncodeToString(body)))
		for _, r := range append(p.Records, Record{Tags: p.Head}) {
			for _, tag := range r.Tags {
				if tag.Value == nil || tag.Name() == "" {
					t.Fatalf("tag without value or name: %+v", tag)
				}
			}
		}
	})
}
