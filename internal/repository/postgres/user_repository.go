// Package postgres implements repository interfaces on PostgreSQL via sqlc.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository/sqlc"
)

const uniqueViolation = "23505"

// UserRepository is the Postgres-backed user store.
type UserRepository struct {
	q *sqlc.Queries
}

// NewUserRepository creates a UserRepository.
func NewUserRepository(db sqlc.DBTX) *UserRepository {
	return &UserRepository{q: sqlc.New(db)}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email: u.Email, PasswordHash: u.PasswordHash, Name: u.Name, Role: string(u.Role),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.ErrEmailTaken
		}
		return err
	}
	*u = *toUser(row)
	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, mapErr(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return toUser(row), nil
}

func toUser(r sqlc.User) *domain.User {
	return &domain.User{
		ID: r.ID, Email: r.Email, PasswordHash: r.PasswordHash, Name: r.Name,
		Role: domain.Role(r.Role), CreatedAt: r.CreatedAt.Time,
	}
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
