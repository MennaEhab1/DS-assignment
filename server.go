package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

type Message struct {
	User string
	Text string
}

type ClientStream struct {
	Ch chan Message
}

type Chat struct {
	mu      sync.Mutex
	clients map[string]chan Message
}

func NewChat() *Chat {
	return &Chat{
		clients: make(map[string]chan Message),
	}
}

func (c *Chat) Join(username string, reply *ClientStream) error {
	c.mu.Lock()
	ch := make(chan Message, 5)
	c.clients[username] = ch
	c.mu.Unlock()

	go c.broadcast(username, Message{
		User: "SERVER",
		Text: fmt.Sprintf("%s joined the chat", username),
	})

	reply.Ch = ch
	return nil
}

func (c *Chat) SendMessage(msg Message, _ *struct{}) error {
	go c.broadcast(msg.User, msg)
	return nil
}

func (c *Chat) broadcast(sender string, msg Message) {
	c.mu.Lock()
	for user, ch := range c.clients {
		if user != sender {
			ch <- msg
		}
	}
	c.mu.Unlock()
}

func main() {
	chat := NewChat()
	rpc.Register(chat)

	l, _ := net.Listen("tcp", ":1234")
	fmt.Println("Server running on :1234")

	for {
		conn, _ := l.Accept()
		go rpc.ServeConn(conn)
	}
}
