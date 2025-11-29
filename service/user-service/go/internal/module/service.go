package module

import (
	"context"

	"github.com/rcontacts-microservice/service/user-service/go/pkg/app"
	"github.com/rcontacts-microservice/service/user-service/go/pkg/utils"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(ctx context.Context, userReg *User) error {
	existUser, err := s.repo.GetByEmail(ctx, userReg.Email)
	if err != nil {
		return err
	}

	if existUser != nil {
		return app.NewError(409, "Email already registered")
	}

	passwordHash, err := utils.Hashed(userReg.Email)
	if err != nil {
		return err
	}
	createUser := &User{
		Username: userReg.Username,
		Name:     userReg.Name,
		Email:    userReg.Email,
		Password: passwordHash,
	}
	errorCreateUser := s.repo.Create(ctx, createUser)
	if errorCreateUser != nil {
		return errorCreateUser
	}
	return nil
}

func (s *Service) Login(ctx context.Context, email string, password string) (string, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", app.NewError(404, "User not found")
	}
	comparePassword, err := utils.Compare(password, user.Password)
	if err != nil {
		return "", err
	}
	if !comparePassword {
		return "", app.NewError(401, "Invalid password")
	}
	token, err := utils.GenerateToken(user.Id, user.Email)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) GetProfile(ctx context.Context, id string) *User {
	user, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil
	}
	if user == nil {
		return nil
	}
	responseUser := &User{
		Id:       user.Id,
		Username: user.Username,
		Name:     user.Name,
		Email:    user.Email,
	}
	return responseUser
}
