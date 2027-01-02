package main

import (
	"context"
	"flag"
	"net"
	"os"
	"os/signal"
	"syscall"

	"tap/src/server"
)

func main() {
	addr := flag.String("addr", server.DefaultAddr, "TCP listen address")
	flag.Parse()

	log := server.NewLogger(os.Stdout, os.Stderr)
	// shortcut: uses 2-room TestWorld until Shawn's YAML engine (#37) replaces it.
	srv := server.NewServer(server.NewTestWorld(), log)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Error("listen_failed", "addr", *addr, "err", err.Error())
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		log.Info("server_shutting_down")
		_ = srv.Close()
	}()

	if err := srv.Serve(ln); err != nil {
		log.Error("serve_failed", "err", err.Error())
		os.Exit(1)
	}
	if ctx.Err() != nil {
		<-shutdownDone
	}
}
