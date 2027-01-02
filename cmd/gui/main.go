package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tap/src/gui"
	"tap/src/netlink"
	"tap/src/view"
	"tap/src/world"
)

const quitGrace = 300 * time.Millisecond

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gui", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:4242", "TAP server address host:port")
	name := flag.String("name", "anate", "username sent with CONNECT")
	listen := flag.String("listen", "127.0.0.1:8080", "address of the page (keep it on localhost)")
	conf := flag.String("conf", "assets/view/config/config_donjon.json", "3D scene config")
	flag.Parse()

	link, err := netlink.Connect(*addr, *name)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer link.Close()

	scene, err := view.NewScene(*conf)
	if err != nil {
		return fmt.Errorf("view: %w", err)
	}

	bridge := gui.New(link).WithSelf(*name).WithScene(scene)
	go bridge.Run()

	log.Printf("open http://%s in your browser", *listen)
	srv := &http.Server{Addr: *listen, Handler: bridge.Handler(), ReadTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	link.Send(world.Request{Name: "QUIT"})
	time.Sleep(quitGrace)
	if err := srv.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
