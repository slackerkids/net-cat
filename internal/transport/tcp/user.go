package tcp

import (
	"bufio"
	"net"
	"sync/atomic"
	"time"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/model"
	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/service"
)

type User struct {
	model.User
	net.Conn
	manager *service.Manager
}

func (u *User) Broadcast(counter *atomic.Int32) {
	defer u.Close()
	sc := bufio.NewScanner(u.Conn)
	for sc.Scan() {
		u.manager.SendMessages(
			model.Message{
				Datetime: time.Now(),
				Name:     u.Name,
				Text:     sc.Text(),
			},
		)
	}
	u.manager.UserLogout(u.Name)
	
	// We increment the counter to add capacity for connection limit
	counter.Add(1)
}

func (u *User) SendMessage(msg string) {
	u.Write([]byte(msg + "\n"))
}
