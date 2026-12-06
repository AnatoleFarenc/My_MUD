package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

type Client struct {
	conn net.Conn
	serv_msgs chan string
	client_msg chan string
}

func (c *Client) launch_input_msg () {
	defer close(c.client_msg)
	go func() {
		input := bufio.NewScanner(os.Stdin)
		for input.Scan() {
			if _, err := fmt.Fprintf(c.conn, "%s\n", input.Text()); err != nil {
				fmt.Fprintln(os.Stderr, "Send Error:", err)
				break
			}
		}
		if err := input.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Input Error:", err)
		}
	}()
}

func Dial (addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil{
		fmt.Fprintln(os.Stderr, "Connection Failed:", err)
		return nil, err
	}
	c := &Client{
		conn: conn, 
		serv_msgs: make(chan string, 64),
		client_msg: make(chan string),
	}
	c.launch_input_msg()
	return c, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Listen(){
	go func() {
		defer close(c.serv_msgs)
		scanner := bufio.NewScanner(c.conn)
		for scanner.Scan() {
			c.serv_msgs <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Read Error:", err)
		} else {
			fmt.Println("Server Closed Connection")
		}
	}()
}


func (c *Client) Messages() <- chan string {
	return c.serv_msgs
}