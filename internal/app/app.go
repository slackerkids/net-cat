package app

import (
	"fmt"
	"net"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/service"
	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/transport/tcp"
)

type App struct {
	server net.Listener
	limit  int
}

func New(port string, limit int) (*App, error) {
	server, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		return nil, fmt.Errorf("app new net listen: %w", err)
	}

	return &App{
		server: server,
		limit:  limit,
	}, nil
}

func (a *App) Start() error {
	manager := service.NewManager()
	go manager.Broadcast()
	transport := tcp.NewTCPTransport(a.limit)

	for {
		conn, err := a.server.Accept()
		if err != nil {
			return fmt.Errorf("app accept connection: %w", err)
		}
		go transport.AcceptConn(conn, manager)
	}
}
