package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	galileosky "github.com/layrz-software/galileosky-protocol"
)

// handle serves one device. A frame is saved before it is acknowledged, because the device forgets it afterwards.
// It closes a connection that sends nothing for idle.
func handle(conn net.Conn, c *capture, idle time.Duration) {
	defer func() { _ = conn.Close() }()
	remote := conn.RemoteAddr().String()
	log.Printf("[%s] connected", remote)
	defer log.Printf("[%s] disconnected", remote)

	conn = idleConn{conn, idle}
	framer := galileosky.NewFramer(galileosky.DefaultMaxFrame)
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 4096), galileosky.DefaultMaxFrame)
	sc.Split(framer.SplitFunc())

	var imei string // only the first packet of a connection has it
	for sc.Scan() {
		frame := sc.Bytes()
		p, err := galileosky.Decode(frame)
		if err == nil && p.IMEI != "" {
			imei = p.IMEI
		}
		if saveErr := c.save(imei, frame); saveErr != nil {
			log.Printf("[%s] capture failed, frame not acknowledged: %v", remote, saveErr)
			return
		}
		unsupported := errors.Is(err, galileosky.ErrUnsupported)
		if err != nil {
			log.Printf("[%s] decode error: %v\n  frame: %s", remote, err, hex.EncodeToString(frame))
			if !unsupported {
				return // no ack: the device keeps the records and retries
			}
		}
		// An unsupported frame is acknowledged once saved, or the device would resend it forever.
		ack, err := galileosky.Ack(frame)
		if err == nil {
			_, err = conn.Write(ack)
		}
		if err != nil {
			log.Printf("[%s] ack failed: %v", remote, err)
			return
		}
		if !unsupported {
			printPacket(remote, imei, p)
		}
	}
	if err := sc.Err(); err != nil {
		log.Printf("[%s] stream error: %v\n  data: %s", remote, err, hex.EncodeToString(framer.BadData()))
	}
}

// idleConn fails a read or a write that takes longer than idle.
type idleConn struct {
	net.Conn
	idle time.Duration
}

func (c idleConn) Read(b []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.idle)); err != nil {
		return 0, err
	}
	return c.Conn.Read(b)
}

func (c idleConn) Write(b []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.idle)); err != nil {
		return 0, err
	}
	return c.Conn.Write(b)
}

// capture writes one line per frame: time, quoted IMEI and bytes.
type capture struct {
	mu sync.Mutex
	w  io.Writer
}

func (c *capture) save(imei string, frame []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := fmt.Fprintf(c.w, "%s %q %X\n", time.Now().UTC().Format(time.RFC3339Nano), imei, frame)
	return err
}
