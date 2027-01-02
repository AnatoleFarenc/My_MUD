package main

import (
	"flag"
	"fmt"
	"os"

	"tap/src/cli"
)

func main() {
	addr := flag.String("addr", "", "server address host:port (empty = local simulator)")
	name := flag.String("name", "player", "username sent with CONNECT")
	flag.Parse()

	if err := cli.Run(*addr, *name); err != nil {
		fmt.Fprintln(os.Stderr, "cli:", err)
		os.Exit(1)
	}
}
