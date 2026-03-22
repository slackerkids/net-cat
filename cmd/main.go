package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const connLimit = 10

type User struct {
	Name string
	Conn net.Conn
}

type Manager struct {
	Req       chan Message
	Conns     map[string]io.Writer
	ConnLimit int
	RegUser   chan User
}

type Message struct {
	Datetime time.Time
	Name     string
	Text     string
}

func NewManager(limit int) *Manager {
	return &Manager{
		Req:       make(chan Message, 1),
		Conns:     make(map[string]io.Writer),
		ConnLimit: limit,
		RegUser:   make(chan User),
	}
}

func (m *Manager) Broadcast() {
	for {
		select {
		case user := <-m.RegUser:
			m.Conns[user.Name] = user.Conn
		case msg := <-m.Req:
			message := fmt.Sprintf("[%s][%s]:%s\n", msg.Datetime.Format(time.DateTime), msg.Name, msg.Text)
			for _, c := range m.Conns {
				c.Write([]byte(message))
			}
		}
	}

}

func HandleConn(req chan<- Message, regUser chan<- User, c net.Conn) {
	sc := bufio.NewScanner(c)
	c.Write([]byte("Enter your name: \n"))
	sc.Scan()
	name := sc.Text()

	regUser <- User{
		Name: name,
		Conn: c,
	}

	for sc.Scan() {
		req <- Message{
			Datetime: time.Now(),
			Name:     name,
			Text:     sc.Text(),
		}
	}

	c.Close()
}

func main() {
	l, err := net.Listen("tcp", ":1")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	manager := NewManager(connLimit)

	go manager.Broadcast()

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go HandleConn(manager.Req, manager.RegUser, conn)
	}

}
