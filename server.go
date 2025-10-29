package main

import (
    "fmt"
    "log"
    "net"
    "net/rpc"
)

type ChatServer struct {
    Messages []string
}

type Message struct {
    Text string
}

func (c *ChatServer) SendMessage(msg Message, reply *[]string) error {
    c.Messages = append(c.Messages, msg.Text)
    *reply = c.Messages
    return nil
}

func main() {
    server := new(ChatServer)
    rpc.Register(server)

    listener, err := net.Listen("tcp", ":1234")
    if err != nil {
        log.Fatal("Listen error:", err)
    }

    fmt.Println("Chat server is running on port 1234...")
    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Println("Connection error:", err)
            continue
        }
        go rpc.ServeConn(conn)
    }
}
