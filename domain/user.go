package domain

import (
	"context"
	"fiber-journal/model"
)

type UserRepository interface {
	GetAll(ctx context.Context) ([]model.User, error)
	GetById(ctx context.Context, id string) (*model.User, error)
	Create(ctx context.Context, user *model.User) (*model.User, error)
	Update(ctx context.Context, user *model.User) (*model.User, error)
	Delete(ctx context.Context, id string) error
}
