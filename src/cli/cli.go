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

func StartInput(c *client.Client) <- chan error {
	errCh := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Print("Message > ")
		for scanner.Scan() {
			c.Send(scanner.Text())
			fmt.Print("Message > ")	
		}
		errCh <- scanner.Err()
	}()
	return errCh
}