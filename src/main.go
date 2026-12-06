package main

import (
	"fmt"
	"os"

	"tap/src/client"
	"tap/src/cli"
)

func main() {
	c, err := client.Dial("localhost:4242")
	if err != nil {
		fmt.Fprintln(os.Stderr, "connection failed:", err)
		os.Exit(1)
	}
	fmt.Println("Connected")

	defer c.Close()
	cli.DisplayMsgs(c)
	if err := cli.ReadInput(c); err != nil {
		fmt.Fprintln(os.Stderr, "Input Error", err)
	}
}
