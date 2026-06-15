package service

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/Prayas-35/AgeLens/internal/models"
	"github.com/Prayas-35/AgeLens/internal/repository"
)

// UserService defines business operations on users
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.User, error)
	GetUserByID(ctx context.Context, id int32) (models.User, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.User, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context) ([]models.User, error)
	ListUsersPaginated(ctx context.Context, limit, offset int32) ([]models.User, error)
}

type userService struct {
	repo     repository.UserRepository
	validate *validator.Validate
}

// NewUserService creates an instance of UserService
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo:     repo,
		validate: validator.New(),
	}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.User, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.User{}, err
	}
	return s.repo.Create(ctx, req.Name, req.Dob.Time())
}

func (s *userService) GetUserByID(ctx context.Context, id int32) (models.User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	age := models.CalculateAge(u.Dob.Time(), time.Now())
	u.Age = &age
	return u, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.User, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.User{}, err
	}
	return s.repo.Update(ctx, id, req.Name, req.Dob.Time())
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context) ([]models.User, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for i := range users {
		age := models.CalculateAge(users[i].Dob.Time(), now)
		users[i].Age = &age
	}
	return users, nil
}

func (s *userService) ListUsersPaginated(ctx context.Context, limit, offset int32) ([]models.User, error) {
	users, err := s.repo.ListPaginated(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for i := range users {
		age := models.CalculateAge(users[i].Dob.Time(), now)
		users[i].Age = &age
	}
	return users, nil
}
