package domain

import (
	"context"
	"time"
)

type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserRepository interface {
	GetRows(ctx context.Context, keyword string, offset, limit int) ([]User, error)
	GetRow(ctx context.Context, id string) (User, error)
	Insert(ctx context.Context, user *User) (int, error)
	Update(ctx context.Context, user *User) (int, error)
}

type UserService interface {
	GetRows(ctx context.Context, keyword string, offset, limit int) ([]User, error)
	GetRow(ctx context.Context, id string) (User, error)
	Insert(ctx context.Context, user *User) (int, error)
	Update(ctx context.Context, user *User) (int, error)
}
