package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := fs.ReadFile(os.DirFS("../testdata"), name+".hex")
	if err != nil {
		t.Fatal(err)
	}
	frame, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

// talk sends data to a handler and returns its answers and its log.
func talk(t *testing.T, w io.Writer, data []byte) ([]byte, string) {
	t.Helper()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if conn, err := ln.Accept(); err == nil {
			handle(conn, &capture{w: w}, 5*time.Second)
		}
	}()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(data); err != nil {
		t.Fatal(err)
	}
	_ = conn.(*net.TCPConn).CloseWrite()
	answers, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	<-done
	return answers, logs.String()
}

func TestHandle(t *testing.T) {
	head, record := fixture(t, "spec_head"), fixture(t, "made_up_record")
	var saved bytes.Buffer
	answers, logs := talk(t, &saved, append(bytes.Clone(head), record...))

	if want := append([]byte{0x02, 0x8F, 0x29, 0x02}, record[len(record)-2:]...); !bytes.Equal(answers, want) {
		t.Errorf("answers = %X, want %X", answers, want)
	}
	lines := strings.Split(strings.TrimSpace(saved.String()), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[1], ` "861230043907626" `+strings.ToUpper(hex.EncodeToString(record))) {
		t.Errorf("capture = %q", lines)
	}
	for _, want := range []string{
		`kind=telemetry imei="861230043907626"`, "battery_voltage            Voltage        = 3.903 V",
		"rssi                       RSSI           = -104 dBm", "UserData       = 7F110102",
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("the log has no %q:\n%s", want, logs)
		}
	}
}

func TestHandleDoesNotAckDamagedFrames(t *testing.T) {
	frame := fixture(t, "made_up_record")
	frame[20] ^= 0xFF
	if answers, logs := talk(t, io.Discard, frame); len(answers) != 0 || !strings.Contains(logs, "CRC mismatch") {
		t.Errorf("answers = %X, log = %s", answers, logs)
	}
}

func TestHandleSavesAndAcksWhatItCannotDecode(t *testing.T) {
	frame := fixture(t, "spec_compressed")
	var saved bytes.Buffer
	answers, logs := talk(t, &saved, frame)
	if !strings.Contains(saved.String(), strings.ToUpper(hex.EncodeToString(frame))) {
		t.Errorf("capture = %q", saved.String())
	}
	if !bytes.Equal(answers, []byte{0x02, 0x59, 0x93}) || !strings.Contains(logs, "unsupported") {
		t.Errorf("answers = %X, log = %s", answers, logs)
	}
}

func TestHandleEscapesTheIMEI(t *testing.T) {
	// The IMEI of this frame is a line feed, a "clear screen" sequence and letters.
	frame, err := hex.DecodeString("011000030A1B5B324A41414141414141414141A759")
	if err != nil {
		t.Fatal(err)
	}
	var saved bytes.Buffer
	_, logs := talk(t, &saved, frame)
	if strings.Count(saved.String(), "\n") != 1 || strings.ContainsRune(saved.String()+logs, 0x1B) {
		t.Errorf("capture = %q, log = %q", saved.String(), logs)
	}
}

func TestHandleClosesSilentDevices(t *testing.T) {
	client, conn := net.Pipe()
	defer func() { _ = client.Close() }()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handle(conn, &capture{w: io.Discard}, 20*time.Millisecond)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the connection is still open")
	}
}

type slowWriter struct{ delay time.Duration }

func (w slowWriter) Write(b []byte) (int, error) {
	time.Sleep(w.delay)
	return len(b), nil
}

func TestHandleAcksAfterASlowSave(t *testing.T) {
	client, conn := net.Pipe()
	defer func() { _ = client.Close() }()
	go handle(conn, &capture{w: slowWriter{300 * time.Millisecond}}, 100*time.Millisecond)
	_ = client.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := client.Write(fixture(t, "spec_head")); err != nil {
		t.Fatal(err)
	}
	ack := make([]byte, 3)
	if _, err := io.ReadFull(client, ack); err != nil || !bytes.Equal(ack, []byte{0x02, 0x8F, 0x29}) {
		t.Errorf("ack = %X, %v", ack, err)
	}
}

// flakyListener fails once, as when the process runs out of file descriptors.
type flakyListener struct {
	net.Listener
	failed bool
}

func (l *flakyListener) Accept() (net.Conn, error) {
	if !l.failed {
		l.failed = true
		return nil, errors.New("too many open files")
	}
	return l.Listener.Accept()
}

func TestServeSurvivesAcceptErrors(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serve(ctx, &flakyListener{Listener: ln}, &capture{w: io.Discard}, time.Second)
	}()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(fixture(t, "spec_head")); err != nil {
		t.Fatal(err)
	}
	ack := make([]byte, 3)
	if _, err := io.ReadFull(conn, ack); err != nil || !bytes.Equal(ack, []byte{0x02, 0x8F, 0x29}) {
		t.Errorf("ack = %X, %v", ack, err)
	}
	cancel()
	<-done
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestHandleDoesNotAckWhatItCannotSave(t *testing.T) {
	if answers, _ := talk(t, brokenWriter{}, fixture(t, "made_up_record")); len(answers) != 0 {
		t.Errorf("answers = %X", answers)
	}
}
