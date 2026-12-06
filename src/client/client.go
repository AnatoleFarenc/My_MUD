package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sync"
)

type Client struct {
	conn net.Conn
	serv_msgs chan string
	client_msg chan string
	outgoing chan string
	done chan struct{}
	once sync.Once
}

func (c *Client) writeLoop() {
	for {
		select {
		case cmd := <-c.outgoing:
			if _, err := fmt.Fprintf(c.conn, "%s\n", cmd); err != nil {
				fmt.Fprintln(os.Stderr, "Send Error:", err)
				return
        	}
		case <- c.done:
			return
		}
	}
}

func (c *Client) listen(){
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
		outgoing: make(chan string),
		done: make(chan struct{}),
	}
	go c.listen()
	go c.writeLoop()
	return c, nil
}

func (c *Client) Close() error {
	var err error
	c.once.Do(func()  {
		close(c.done)
		err = c.conn.Close()
	})
	return err
}

func (c *Client) Messages() <- chan string {
	return c.serv_msgs
}

func (c *Client) Send(cmd string) {
	select {
	case c.outgoing <- cmd:
	case <- c.done:
	}
}