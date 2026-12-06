package cli

import (
	"bufio"
	"fmt"
	"os"

	"tap/src/client"
)

func DisplayMsgs(c *client.Client) <- chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for line := range c.Messages() {
			fmt.Println("\n[Server]:", line)
			fmt.Print("Message > ")
		}
	}()
	return done
}

func ReadInput(c *client.Client) error {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Message > ")
	for scanner.Scan() {
		fmt.Print("Message > ")
		c.Send(scanner.Text())
	}
	return scanner.Err()
}