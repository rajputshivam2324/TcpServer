package main

import (
	"fmt"
	"log"
	"net"
)

// Server Struct
type server struct {
	listenAddress string        //our server listen port address
	ln            net.Listener  //tcp listner which will accept incoming request
	quitch        chan struct{} //Channel by which we can send message to close server
	msgch         chan []byte   // channel which sent received message
}

// Constructor function
func newServer(listenAddress string) *server {
	return &server{
		listenAddress: listenAddress,
		quitch:        make(chan struct{}),
		msgch:         make(chan []byte, 10),
	}
}

// start function
func (s *server) Start() error {
	ln, err := net.Listen("tcp", s.listenAddress) //it makes tcp socket ,which accepts client connection request
	if err != nil {
		return err
	}
	defer ln.Close()
	s.ln = ln
	go s.acceptLoop() // this starts go routine which will continuously accept connection request
	<-s.quitch
	close(s.msgch) //during shutdown it will stop message channel
	return nil
}

// accept loop
// it accepts new connection in infinite loop
// if error comes it will print error ,if new client comes it will print its address
// It will new go routine for every new client
func (s *server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			fmt.Println("accept error: ", err)
			continue
		}
		fmt.Println("new connection to the server:", conn.RemoteAddr())
		go s.readLoop(conn)
	}
}

// Read Loop
// It will run for every client
// In this if error comes(like client disconnected),loop will break
// otherwise received message will sent to message channel
func (s *server) readLoop(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 2048)
	for {
		n, err := conn.Read(buf) //it reads the data sent by client
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}
		msg := buf[:n]
		s.msgch <- msg
		fmt.Println(string(msg))
	}
}

// Main function
// Creates server at port 3000
func main() {
	servers := newServer(":3000")
	go func() {
		for msg := range servers.msgch {
			fmt.Println("received msg from connection ", string(msg)) //it prints the message received from message channel
		}
	}()
	log.Fatal(servers.Start()) //if error comes in start function , it exits the program
}
