package galileosky

import (
	"fmt"
	"testing"
)

func TestBitsOn(t *testing.T) {
	b := Bits(0b1000_0000_0000_0101)
	for i, want := range map[int]bool{-1: false, 0: true, 1: false, 2: true, 14: false, 15: true, 16: false, 64: false} {
		if got := b.On(i); got != want {
			t.Errorf("On(%d) = %t, want %t", i, got, want)
		}
	}
}

func TestStrings(t *testing.T) {
	for _, c := range []struct {
		in   fmt.Stringer
		want string
	}{
		{KindHead, "head"},
		{KindTelemetry, "telemetry"},
		{KindCommand, "command"},
		{Kind(9), "Kind(9)"},
		{Bits(5), "5 (0b101)"},
		{IButton(0x1A2B3C), "1A2B3C"},
		{MAC{0x00, 0x1A, 0x2B, 0x3C, 0x4D, 0x5E}, "00:1a:2b:3c:4d:5e"},
	} {
		if got := c.in.String(); got != c.want {
			t.Errorf("%T = %q, want %q", c.in, got, c.want)
		}
	}
}
