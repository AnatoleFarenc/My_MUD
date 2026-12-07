package client

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"
)

// next returns the next message or fails the test after one second.
func next(t *testing.T, c *Client) (string, bool) {
	t.Helper()
	select {
	case msg, ok := <-c.Messages():
		return msg, ok
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for a message")
		return "", false
	}
}

func TestRoundTrip(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		fmt.Fprintln(conn, "OK hello proto=1")
		line, _ := bufio.NewReader(conn).ReadString('\n')
		fmt.Fprint(conn, "OK echo "+line)
	}()

	c, err := Dial(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if msg, _ := next(t, c); msg != "OK hello proto=1" {
		t.Fatalf("greeting: got %q", msg)
	}
	c.Send("LOOK")
	if msg, _ := next(t, c); msg != "OK echo LOOK" {
		t.Fatalf("echo: got %q", msg)
	}
}

func TestServerCloses(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		conn, _ := ln.Accept()
		conn.Close() // server hangs up immediately
	}()

	c, err := Dial(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if _, ok := next(t, c); ok {
		t.Fatal("expected Messages() to be closed")
	}
}

func TestCloseTwiceAndSendAfterClose(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() { ln.Accept() }()

	c, err := Dial(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	c.Close()        // must not panic
	c.Send("LOOK")   // must not panic nor block
}