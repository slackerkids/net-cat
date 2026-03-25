package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/assets"
)

const (
	connLimit   = 3
	defaultPort = "8989"
)

type User struct {
	Name      string
	Conn      net.Conn
	Connected chan bool
}

type Manager struct {
	Req          chan Message
	Conns        map[string]io.Writer
	ConnLimit    int
	UserRegister chan User
	UserLogout   chan User
}

type Message struct {
	Datetime time.Time
	Name     string
	Text     string
}

type HandleConnArgs struct {
	req          chan<- Message
	UserRegister chan<- User
	UserLogout   chan<- User
	c            net.Conn
}

func NewManager(limit int) *Manager {
	return &Manager{
		Req:          make(chan Message, 1),
		Conns:        make(map[string]io.Writer),
		ConnLimit:    limit,
		UserRegister: make(chan User, 1),
		UserLogout:   make(chan User, 1),
	}
}

func (m *Manager) Broadcast() {
	for {
		select {
		case user := <-m.UserRegister:
			if _, ok := m.Conns[user.Name]; ok {
				fmt.Fprintf(user.Conn, "username: %s already taken.\n", user.Name)
				user.Connected <- false
				continue
			}

			if len(m.Conns) >= m.ConnLimit {
				fmt.Fprintf(user.Conn, "server is full\n")
				user.Connected <- false
				continue
			}

			m.Conns[user.Name] = user.Conn
			user.Connected <- true
		case userLogout := <-m.UserLogout:
			delete(m.Conns, userLogout.Name)
			m.SendMessages(fmt.Sprintf("%s has left our chat...\n", userLogout.Name))
		case msg := <-m.Req:
			message := formatMessage(msg)
			m.SendMessages(message)
		}
	}

}

func (m *Manager) SendMessages(msg string) {
	for _, c := range m.Conns {
		c.Write([]byte(msg))
	}
}

func formatMessage(msg Message) string {
	return fmt.Sprintf("[%s][%s]: %s\n", msg.Datetime.Format(time.DateTime), msg.Name, msg.Text)
}

func HandleConn(input HandleConnArgs) {
	defer input.c.Close()
	sc := bufio.NewScanner(input.c)
	input.c.Write(assets.Logo)
	sc.Scan()
	name := sc.Text()

	successCh := make(chan bool, 1)
	input.UserRegister <- User{
		Name:      name,
		Conn:      input.c,
		Connected: successCh,
	}

	if !<-successCh {
		return
	}

	for sc.Scan() {
		input.req <- Message{
			Datetime: time.Now(),
			Name:     name,
			Text:     sc.Text(),
		}
	}

	input.UserLogout <- User{
		Name: name,
		Conn: input.c,
	}

}

func main() {
	args := os.Args[1:]
	var port string

	switch len(args) {
	case 0:
		port = defaultPort
	case 1:
		port = args[0]
	default:
		os.Exit(1)
	}

	l, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
	fmt.Println("Listening on the port:", port)

	manager := NewManager(connLimit)

	go manager.Broadcast()

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go HandleConn(HandleConnArgs{
			req:          manager.Req,
			c:            conn,
			UserRegister: manager.UserRegister,
			UserLogout:   manager.UserLogout,
		})

	}

}
