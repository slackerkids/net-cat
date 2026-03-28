package service

import (
	"fmt"
	"sync"
	"time"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/model"
)

type Manager struct {
	Req            chan model.Message
	Conns          map[string]Sender
	mu             sync.RWMutex
	MessageHistory []string
}

func NewManager() *Manager {
	return &Manager{
		Req:            make(chan model.Message, 1),
		Conns:          make(map[string]Sender),
		MessageHistory: nil,
	}
}

func (m *Manager) Broadcast() {
	for msg := range m.Req {
		message := FormatMessage(msg)
		m.sendMessages(message)
	}
}

func (m *Manager) AddUser(user User) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Conns[user.Name]; ok {
		user.SendMessage(fmt.Sprintf("username: %s already taken.", user.Name))
		return false
	}

	m.Conns[user.Name] = user.Sender
	for _, msg := range m.MessageHistory {
		user.SendMessage(msg)
	}

	m.sendMessages(fmt.Sprintf("%s has joined our chat...", user.Name))
	return true
}

func (m *Manager) UserLogout(username string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Conns, username)
	m.sendMessages(fmt.Sprintf("%s has left our chat...", username))
}

func (m *Manager) sendMessages(msg string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.MessageHistory = append(m.MessageHistory, msg)

	for _, c := range m.Conns {
		c.SendMessage(msg)
	}
}

func (m *Manager) SendMessages(msg model.Message) {
	m.Req <- msg
}

func FormatMessage(msg model.Message) string {
	return fmt.Sprintf("[%s][%s]: %s", msg.Datetime.Format(time.DateTime), msg.Name, msg.Text)
}
