package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/GowriChandanaPB/go-user-api/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgtype"

)

type UserRepository struct {
	db *sqlc.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: sqlc.New(pool),
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	name string,
	dob time.Time,
) (sqlc.User, error) {

	user, err := r.db.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob: pgtype.Date{
	Time:  dob,
	Valid: true,
},

	})
	if err != nil {
		return sqlc.User{}, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) Get(
	ctx context.Context,
	id int32,
) (sqlc.User, error) {

	user, err := r.db.GetUser(ctx, id)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) List(
	ctx context.Context,
) ([]sqlc.User, error) {

	users, err := r.db.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

func (r *UserRepository) Update(
	ctx context.Context,
	id int32,
	name string,
	dob time.Time,
) (sqlc.User, error) {

	user, err := r.db.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob: pgtype.Date{
	Time:  dob,
	Valid: true,
},

	})
	if err != nil {
		return sqlc.User{}, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) Delete(
	ctx context.Context,
	id int32,
) error {

	if err := r.db.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
