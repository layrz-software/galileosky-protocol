package galileosky

import (
	"bytes"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
)

func TestCutFrameIsRejected(t *testing.T) {
	for _, name := range []string{"made_up_record", "sample_record"} {
		t.Run(name, func(t *testing.T) {
			frame := fixture(t, name)
			for n := 1; n < len(frame); n++ {
				cut := frame[:n]
				if p, err := Decode(cut); p != nil || !errors.Is(err, ErrBadData) {
					t.Fatalf("Decode of %d bytes = %v, %v", n, p, err)
				}
				frames, framer, err := scanFrames(cut, DefaultMaxFrame)
				if len(frames) != 0 || !errors.Is(err, ErrTruncated) {
					t.Fatalf("Framer with %d bytes = %d frames, %v", n, len(frames), err)
				}
				if !bytes.Equal(framer.BadData(), cut) {
					t.Fatalf("BadData with %d bytes = %X", n, framer.BadData())
				}
			}
		})
	}
}

// A body cut by the device itself has a valid length and CRC.
func TestCutBodyKeepsWhatItRead(t *testing.T) {
	for _, name := range []string{"made_up_record", "sample_record"} {
		t.Run(name, func(t *testing.T) {
			frame := fixture(t, name)
			body := frame[prefixLen : len(frame)-crcLen]
			all := allTags(mustDecode(t, frame))
			for n := 1; n < len(body); n++ {
				p := mustDecode(t, frameWith(t, hex.EncodeToString(body[:n])))
				got := allTags(p)
				if len(got) > len(all) || len(got) > 0 && !reflect.DeepEqual(got, all[:len(got)]) {
					t.Fatalf("body of %d bytes: tags = %v", n, got)
				}
				if !bytes.HasSuffix(body[:n], p.Unparsed) {
					t.Fatalf("body of %d bytes: unparsed = %X", n, p.Unparsed)
				}
				if len(got) == 0 && len(p.Unparsed) != n {
					t.Fatalf("body of %d bytes: lost bytes, unparsed = %X", n, p.Unparsed)
				}
			}
		})
	}
}

func allTags(p *Packet) []Tag {
	tags := append([]Tag{}, p.Head...)
	for _, r := range p.Records {
		tags = append(tags, r.Tags...)
	}
	return tags
}

func TestDecodeCommandTextWithoutLength(t *testing.T) {
	p := mustDecode(t, frameWith(t, "E1"))
	if !bytes.Equal(p.Unparsed, []byte{tagCommandText}) || len(p.Head) != 0 || len(p.Records) != 0 {
		t.Errorf("packet = %+v", p)
	}
}

func TestDecodeExtendedBlockTooShort(t *testing.T) {
	got := recordWith(t, "FE010001").Tags
	want := []Tag{{ID: tagExtendedBlock, Value: Unknown{0x01}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %v, want %v", got, want)
	}
}
