package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
)

type Message struct {
	User string
	Text string
}

type ClientStream struct {
	Ch chan Message
}

func main() {
	client, _ := rpc.Dial("tcp", "127.0.0.1:1234")

	fmt.Print("Enter username: ")
	reader := bufio.NewReader(os.Stdin)
	username, _ := reader.ReadString('\n')
	username = username[:len(username)-1]

	
	var stream ClientStream
	client.Call("Chat.Join", username, &stream)

	
	go func() {
		for msg := range stream.Ch {
			fmt.Printf("\n%s: %s\n> ", msg.User, msg.Text)
		}
	}()

	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		text = text[:len(text)-1]

		if text == "exit" {
			return
		}

		client.Call("Chat.SendMessage",
			Message{User: username, Text: text},
			new(struct{}))
	}
}
