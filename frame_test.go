package galileosky

import (
	"bufio"
	"bytes"
	"errors"
	"reflect"
	"testing"
	"testing/iotest"
)

// scanFrames reads in one byte at a time and returns the frames found.
func scanFrames(in []byte, maxFrame int) ([][]byte, *Framer, error) {
	f := NewFramer(maxFrame)
	sc := bufio.NewScanner(iotest.OneByteReader(bytes.NewReader(in)))
	sc.Buffer(nil, DefaultMaxFrame)
	sc.Split(f.SplitFunc())
	var frames [][]byte
	for sc.Scan() {
		frames = append(frames, bytes.Clone(sc.Bytes()))
	}
	return frames, f, sc.Err()
}

func TestFramer(t *testing.T) {
	a, b := frameWith(t, "100100"), frameWith(t, "100200460100")
	unsent := bytes.Clone(a)
	unsent[2] |= 0x80
	tests := []struct {
		name   string
		in     []byte
		max    int
		frames [][]byte
		want   error
	}{
		{"nothing", nil, 100, nil, nil},
		{"two frames", append(bytes.Clone(a), b...), 100, [][]byte{a, b}, nil},
		{"unsent flag is not length", unsent, 100, [][]byte{unsent}, nil},
		{"compressed", fixture(t, "spec_compressed"), 100, [][]byte{fixture(t, "spec_compressed")}, nil},
		{"cut header", a[:2], 100, nil, ErrTruncated},
		{"cut body", append(bytes.Clone(a), b[:5]...), 100, [][]byte{a}, ErrTruncated},
		{"unknown header", append(bytes.Clone(a), 0x55, 0, 0, 0), 100, [][]byte{a}, ErrBadHeader},
		{"empty body", []byte{1, 0, 0, 0, 0}, 100, nil, ErrBadLength},
		{"too large", b, len(b) - 1, nil, ErrFrameTooLarge},
		{"exactly the maximum", b, len(b), [][]byte{b}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			frames, f, err := scanFrames(tt.in, tt.max)
			if !errors.Is(err, tt.want) || !reflect.DeepEqual(frames, tt.frames) {
				t.Errorf("frames = %X, err = %v", frames, err)
			}
			if tt.want != nil && len(f.BadData()) == 0 {
				t.Error("the offending bytes were not kept")
			}
		})
	}
}
