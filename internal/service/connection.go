package service

import (
	"net"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/model"
)

type HandleConnArgs struct {
	req          chan<- model.Message
	UserRegister chan<- User
	UserLogout   chan<- User
	c            net.Conn
}
