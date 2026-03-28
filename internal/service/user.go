package service

import (
	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/model"
)

type User struct {
	model.User
	Sender
}
