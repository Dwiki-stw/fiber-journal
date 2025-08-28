package repository

import (
	"context"
	"fiber-journal/domain"
	"fiber-journal/model"

	"gorm.io/gorm"
)

type auth struct {
	db *gorm.DB
}

func NewAuth(db *gorm.DB) domain.AuthRepository {
	return &auth{db: db}
}

func (r *auth) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *auth) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}
