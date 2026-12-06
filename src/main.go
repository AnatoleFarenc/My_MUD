package main

import (
	"fmt"
	"os"
	"tap/src/client"

)

func main() {
	c, err := client.Dial("localhost:4242")
	if err != nil {
		fmt.Fprintln(os.Stderr, "connection failed:", err)
	}
	defer c.Close()
	fmt.Println("connection success")
	c.Listen()
	for line := range c.Messages() {
		fmt.Println("recieve:", line)
	}
}

// func main() {
// 	conn, err := net.Dial("tcp", "localhost:4242")
// 	if err != nil {
// 		fmt.Fprintln(os.Stderr, "Connection Faild", err)
// 		os.Exit(1)
// 	}
// 	fmt.Println("Connection Sucess")
// 	defer conn.Close()

// 	done := make(chan struct{})
// 	go func() {
// 		scanner := bufio.NewScanner(conn)
// 		for scanner.Scan() {
// 			fmt.Println("<", scanner.Text())
// 		}
// 		if err := scanner.Err(); err != nil {
// 			fmt.Fprintln(os.Stderr, "read error:", err)
// 		} else {
// 			fmt.Println("Server closed Connection")
// 		}
// 		close(done)
// 	}()

// 	input := bufio.NewScanner(os.Stdin)
// 	for input.Scan() {
// 		if _, err := fmt.Fprintf(conn, "%s\n", input.Text()); err != nil {
// 			fmt.Fprintln(os.Stderr, "send error", err)
// 			break
// 		}
// 	}
// 	if err := input.Err(); err != nil{
// 		fmt.Fprintln(os.Stderr, "Input error:", err)
// 	}
	
// 	conn.Close()
// 	<- done
// }
