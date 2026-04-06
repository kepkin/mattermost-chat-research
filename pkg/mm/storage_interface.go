package mm

import (
	"context"
	"io"
)

type UserIDToRole interface {
	GetRole(userID string) string
	GetLogin(userID string) string
}

type Formatter interface {
	Write(data []StoredMMPost, w io.Writer) error
}

type Storage struct {
	Formatter Formatter
	Roles     UserIDToRole
	Logins    UserIDToLogin
	Writer    io.Writer
}

func (s *Storage) Write(data []StoredMMPost) error {
	for i := range data {
		if s.Logins != nil {
			login, err := s.Logins.GetLogin(context.TODO(), data[i].MMPost.UserId)
			if err == nil {
				data[i].UserLogin = login
			}
		}
		if s.Roles != nil {
			role := s.Roles.GetRole(data[i].MMPost.UserId)
			data[i].MMPost.UserId = role
			data[i].UserLogin = role
		}
	}
	return s.Formatter.Write(data, s.Writer)
}

type StoredMMPost struct {
	MMPost
	UserLogin    string `json:"user_login"`
	Channel      string `json:"channel"`
	ParentThread string `json:"parent_thread"`
}
