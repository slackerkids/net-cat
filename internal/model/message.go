package model

import "time"

type Message struct {
	Datetime time.Time
	Name     string
	Text     string
}
