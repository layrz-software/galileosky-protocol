package main

import (
	"fmt"
	"log"
	"strings"

	galileosky "github.com/layrz-software/galileosky-protocol"
)

// printPacket logs a human-readable summary of p received from remote.
func printPacket(remote, imei string, p *galileosky.Packet) {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] packet kind=%s imei=%q unsent=%t records=%d\n", remote, p.Kind(), imei, p.Unsent, len(p.Records))
	printTags(&b, p.Head)
	for i, r := range p.Records {
		at := "unknown"
		if t, ok := r.Time(); ok {
			at = t.Format("2006-01-02 15:04:05.000 UTC")
		}
		fmt.Fprintf(&b, "  record %d time=%s\n", i+1, at)
		printTags(&b, r.Tags)
	}
	if len(p.Unparsed) > 0 {
		fmt.Fprintf(&b, "  unparsed: %X\n", p.Unparsed)
	}
	log.Print(strings.TrimRight(b.String(), "\n"))
}

func printTags(b *strings.Builder, tags []galileosky.Tag) {
	for _, t := range tags {
		class := strings.TrimPrefix(fmt.Sprintf("%T", t.Value), "galileosky.")
		fmt.Fprintf(b, "    %-26s %-14s = %s\n", t.Name(), class, describe(t.Value))
	}
}

// describe renders a value. Bytes are shown in hexadecimal.
func describe(v galileosky.Value) string {
	switch v := v.(type) {
	case galileosky.UserData:
		return fmt.Sprintf("%X", []byte(v))
	case galileosky.Unknown:
		return fmt.Sprintf("%X", []byte(v))
	case galileosky.Binary:
		return fmt.Sprintf("%X", []byte(v))
	case galileosky.Text:
		return fmt.Sprintf("%q", string(v))
	case galileosky.Timestamp:
		return v.Format("2006-01-02 15:04:05 UTC")
	case galileosky.Position:
		return fmt.Sprintf("lat=%.6f lon=%.6f satellites=%d valid=%t", v.Lat, v.Lon, v.Satellites, v.Valid())
	case galileosky.Motion:
		return fmt.Sprintf("speed=%.1f km/h course=%.1f", v.Speed, v.Course)
	case galileosky.Voltage:
		return fmt.Sprintf("%.3f V", float64(v))
	case galileosky.Temperature:
		return fmt.Sprintf("%v C", float64(v))
	case galileosky.RSSI:
		return fmt.Sprintf("%d dBm", int8(v))
	default:
		return fmt.Sprintf("%+v", v)
	}
}
