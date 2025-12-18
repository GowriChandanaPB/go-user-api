package service

import (
	"context"
	"fmt"
	"time"

	"github.com/GowriChandanaPB/go-user-api/internal/repository"
	"github.com/GowriChandanaPB/go-user-api/db/sqlc"
)

type UserWithAge struct {
	ID   int32
	Name string
	Dob  time.Time
	Age  int
}

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(
	ctx context.Context,
	name string,
	dob string,
) (sqlc.User, error) {

	dobTime, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("invalid dob format")
	}

	return s.repo.Create(ctx, name, dobTime)
}

func (s *UserService) GetUser(
	ctx context.Context,
	id int32,
) (sqlc.User, int, error) {

	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return sqlc.User{}, 0, err
	}

	age := calculateAge(user.Dob.Time)
	return user, age, nil
}

func (s *UserService) ListUsers(
	ctx context.Context,
) ([]UserWithAge, error) {

	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]UserWithAge, 0, len(users))
	for _, u := range users {
		result = append(result, UserWithAge{
			ID:   u.ID,
			Name: u.Name,
			Dob:  u.Dob.Time,
			Age:  calculateAge(u.Dob.Time),
		})
	}

	return result, nil
}

func (s *UserService) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob string,
) (sqlc.User, error) {

	dobTime, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("invalid dob format")
	}

	return s.repo.Update(ctx, id, name, dobTime)
}

func (s *UserService) DeleteUser(
	ctx context.Context,
	id int32,
) error {
	return s.repo.Delete(ctx, id)
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}
