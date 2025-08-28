package service

import (
	"context"
	"errors"
	"fiber-journal/domain"
	"fiber-journal/dto"
	"fiber-journal/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	repo   domain.AuthRepository
	jwtKey []byte
}

func NewAuthService(repo domain.AuthRepository, jwtKey []byte) domain.AuthService {
	return &authService{repo: repo, jwtKey: jwtKey}
}

func (a *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := a.repo.GetUserByEmail(ctx, req.Email)
	//checking email
	if err != nil {
		return nil, errors.New("invalid password or email")
	}

	//checking password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Pass), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid password or email")
	}

	//create jwt token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString(a.jwtKey)

	if err != nil {
		return nil, errors.New("could not generate token")
	}

	resp := dto.LoginResponse{
		ID:    user.ID,
		Name:  user.Name,
		Token: tokenString,
	}

	return &resp, nil
}

func (a *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	//checking email
	existing, _ := a.repo.GetUserByEmail(ctx, req.Email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	//hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Pass), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("could not hash password")
	}

	//create model user
	user := &model.User{
		Name:  req.Name,
		Email: req.Email,
		Pass:  string(hashed),
	}

	//save to database
	saved, err := a.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return &dto.RegisterResponse{
		ID:    saved.ID,
		Name:  saved.Name,
		Email: saved.Email,
	}, nil
}
