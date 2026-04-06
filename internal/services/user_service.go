package services

import (
	"github.com/mike7772/go-boilerplate/internal/errors"
	"github.com/mike7772/go-boilerplate/internal/models"
	"github.com/mike7772/go-boilerplate/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	GetByID(id string) (*models.User, error)
	Create(name, email, password string) (*models.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetByID(id string) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("user not found")
		}
		return nil, errors.Internal(err)
	}
	return user, nil
}

func (s *userService) Create(name, email, password string) (*models.User, error) {
	existing, _ := s.repo.FindByEmail(email)
	if existing != nil {
		return nil, errors.Conflict("email already in use")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.Internal(err)
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hash),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, errors.Internal(err)
	}
	return user, nil
}
