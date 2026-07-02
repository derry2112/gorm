package service

import (
	"errors"
	"strings"

	"go.mod/internal/model"
	"go.mod/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type Create struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type Update struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type UserService interface {
	Create(input *Create) (*model.User, error)
	GetAll(page, limit int) ([]*model.User, error)
	GetByID(id uint) (*model.User, error)
	Update(id uint, input Update) (*model.User, error)
	Delete(id uint) error
}

type userService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) UserService {
	return &userService{repository: repository}
}

func (s *userService) Create(input *Create) (*model.User, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}
	if _, err := s.repository.GetUserByEmail(email); err == nil {
		return nil, ErrEmailAlreadyExists
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	user := &model.User{
		Name:  name,
		Email: email,
	}
	if err := s.repository.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) GetAll(page, limit int) ([]*model.User, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.repository.GetAllUsers(page, limit)
}

func (s *userService) GetByID(id uint) (*model.User, error) {
	if id == 0 {
		return nil, ErrInvalidInput
	}
	return s.repository.GetUserByID(id)
}

func (s *userService) Update(id uint, input Update) (*model.User, error) {
	if id == 0 {
		return nil, ErrInvalidInput
	}

	user, err := s.repository.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		name := strings.TrimSpace(input.Name)
		if name == "" {
			return nil, ErrInvalidInput
		}
		user.Name = name
	}

	if input.Email != "" {
		email := strings.ToLower(strings.TrimSpace(input.Email))
		if email == "" {
			return nil, ErrInvalidInput
		}

		existing, findErr := s.repository.GetUserByEmail(email)
		if findErr == nil && existing.ID != user.ID {
			return nil, ErrEmailAlreadyExists
		}
		if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			return nil, findErr
		}
		user.Email = email
	}
	if err := s.repository.UpdateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Delete(id uint) error {
	if id == 0 {
		return ErrInvalidInput
	}
	return s.repository.DeleteUser(int(id))
}
