package netlink

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
)

// fakeServer greets, reads one line (the CONNECT) and answers with reply.
func fakeServer(t *testing.T, reply string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		fmt.Fprint(c, "OK hello proto=1\n")
		bufio.NewReader(c).ReadString('\n')
		fmt.Fprint(c, reply)
	}()
	return ln.Addr().String()
}

func TestConnectOK(t *testing.T) {
	l, err := Connect(fakeServer(t, "OK connected\n"), "anate")
	if err != nil {
		t.Fatal(err)
	}
	l.conn.Close()
}

func TestConnectNameInUse(t *testing.T) {
	_, err := Connect(fakeServer(t, "ERR 201 NAME_IN_USE\n"), "anate")
	if err == nil || !strings.Contains(err.Error(), "201") {
		t.Fatalf("want a 201 error, got %v", err)
	}
}

func TestConnectBadName(t *testing.T) {
	_, err := Connect("127.0.0.1:1", "two words")
	if err == nil || !strings.Contains(err.Error(), "invalid username") {
		t.Fatalf("want an invalid username error, got %v", err)
	}
}