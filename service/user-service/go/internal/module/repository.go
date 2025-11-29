package module

import "context"

type Repository interface {
	Create(ctx context.Context, u *User) error
	GetById(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, mail string) (*User, error)
}
