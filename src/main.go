package main

// import (
// 	"fmt"
// 	"os"

// 	"tap/src/cli"
// 	"tap/src/client"
// )

// func main() {
// 	c, err := client.Dial("localhost:4242")
// 	if err != nil {
// 		fmt.Fprintln(os.Stderr, "connection failed:", err)
// 		os.Exit(1)
// 	}
// 	fmt.Println("Connected")

// 	defer c.Close()

// 	displayDone := cli.DisplayMsgs(c)
// 	inputDone := cli.StartInput(c)

// 	select {
// 	case <- displayDone:
// 		fmt.Println("\nServer closed the connection")
// 	case err := <- inputDone:
// 		if err != nil {
//             fmt.Fprintln(os.Stderr, "input error:", err)
//         }
// 	}
// }

import (
	"fmt"

	// "tap/src/protocol"
)

func main() {
	// responce, _ := protocol.CheackHeader("OK test")
	// fmt.Println(responce)

	// fmt.Println(len("ERR 418"))
	
	test := 3
	print()
}
