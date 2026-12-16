// Command example is a TCP server that acknowledges and prints what Galileosky devices send.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"time"
)

const acceptRetry = 100 * time.Millisecond

func main() {
	host := flag.String("host", "", "address to listen on (default all interfaces)")
	port := flag.Int("port", 5599, "TCP port to listen on")
	path := flag.String("capture", "capture.log", "file that keeps every frame received")
	idle := flag.Duration("idle", 15*time.Minute, "close a connection after this long without data")
	flag.Parse()

	file, err := os.OpenFile(*path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(*host, strconv.Itoa(*port)))
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	serve(ctx, ln, &capture{w: file}, *idle)
	stop()
	if err := file.Close(); err != nil {
		log.Fatal(err)
	}
}

// serve accepts devices on ln until ctx is done.
func serve(ctx context.Context, ln net.Listener, c *capture, idle time.Duration) {
	log.Printf("listening on %s (Ctrl-C to stop)", ln.Addr())

	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		conns = map[net.Conn]struct{}{}
	)
	stop := context.AfterFunc(ctx, func() {
		log.Print("shutting down")
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for conn := range conns {
			_ = conn.Close()
		}
	})
	defer stop()

	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			wg.Wait()
			return
		}
		if err != nil {
			log.Printf("accept error, retrying: %v", err)
			time.Sleep(acceptRetry)
			continue
		}
		mu.Lock()
		conns[conn] = struct{}{}
		mu.Unlock()
		if ctx.Err() != nil {
			_ = conn.Close()
		}
		wg.Go(func() {
			handle(conn, c, idle)
			mu.Lock()
			delete(conns, conn)
			mu.Unlock()
		})
	}
}
