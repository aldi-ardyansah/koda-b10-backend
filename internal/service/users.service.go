package service

import (
	"context"
	"errors"
	"strings"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/dto"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/model"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
	"github.com/aldi-ardyansah/koda-b10-backend/pkg/a2id"
)

var ErrInvalidCredentials = errors.New("email or password is incorrect")

type UsersService struct {
	repo *repository.UsersRepository
}

func NewUsersService(repo *repository.UsersRepository) *UsersService {
	return &UsersService{repo: repo}
}

func (s *UsersService) Register(ctx context.Context, request dto.RegisterRequest) (model.User, error) {
	name := strings.TrimSpace(request.Name)
	email := strings.ToLower(strings.TrimSpace(request.Email))
	if name == "" || email == "" || request.Password == "" {
		return model.User{}, errors.New("name, email, and password are required")
	}
	if len(request.Password) < 6 {
		return model.User{}, errors.New("password must be at least 6 characters")
	}
	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return model.User{}, repository.ErrEmailExists
	} else if !errors.Is(err, repository.ErrUserNotFound) {
		return model.User{}, err
	}

	hash, err := a2id.HashPassword(request.Password)
	if err != nil {
		return model.User{}, err
	}
	return s.repo.Create(ctx, name, email, hash)
}

func (s *UsersService) Login(ctx context.Context, email, password string) (model.User, error) {
	user, err := s.repo.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return model.User{}, ErrInvalidCredentials
		}
		return model.User{}, err
	}
	if err := a2id.ComparePassword(user.PasswordHash, password); err != nil {
		return model.User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *UsersService) GetAll(ctx context.Context) ([]model.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *UsersService) GetByID(ctx context.Context, id int64) (model.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UsersService) Create(ctx context.Context, request dto.RegisterRequest) (model.User, error) {
	return s.Register(ctx, request)
}

func (s *UsersService) Update(ctx context.Context, id int64, request dto.UpdateUserRequest) (model.User, error) {
	if request.Name == nil && request.Email == nil {
		return model.User{}, errors.New("name or email is required")
	}
	if request.Name != nil {
		value := strings.TrimSpace(*request.Name)
		if value == "" {
			return model.User{}, errors.New("name cannot be empty")
		}
		request.Name = &value
	}
	if request.Email != nil {
		value := strings.ToLower(strings.TrimSpace(*request.Email))
		if value == "" || !strings.Contains(value, "@") {
			return model.User{}, errors.New("valid email is required")
		}
		request.Email = &value
	}
	return s.repo.Update(ctx, id, request.Name, request.Email)
}

func (s *UsersService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
