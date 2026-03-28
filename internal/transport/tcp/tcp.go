package tcp

import (
	"bufio"
	"net"
	"sync/atomic"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/assets"
	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/model"
	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/service"
)

type TCPTransport struct {
	connectionLimit *atomic.Int32
}

func NewTCPTransport(limit int) *TCPTransport {
	atom := atomic.Int32{}
	atom.Add(int32(limit))
	return &TCPTransport{
		connectionLimit: &atom,
	}
}

func (t *TCPTransport) AcceptConn(conn net.Conn, manager *service.Manager) {
	if t.IsFull() {
		conn.Close()
		return
	}
	t.connectionLimit.Add(-1)

	conn.Write(assets.Logo)

	var name string
	sc := bufio.NewScanner(conn)
	sc.Scan()
	name = sc.Text()
	user := &User{
		User: model.User{
			Name: name,
		},
		Conn:    conn,
		manager: manager,
	}
	if !manager.UserLogin(service.User{
		User:   user.User,
		Sender: user,
	}) {
		conn.Close()
		return
	}

	go user.Broadcast(t.connectionLimit)
}

func (t *TCPTransport) IsFull() bool {
	return t.connectionLimit.Load() <= 0
}
