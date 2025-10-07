package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/emilversiontwo/auth-service/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, q Querier, u *model.User) (string, error)
	GetByID(ctx context.Context, q Querier, id string) (*model.User, error)
	GetByEmail(ctx context.Context, q Querier, email string) (*model.User, error)
	Update(ctx context.Context, q Querier, u *model.User, id string) (string, error)
	Delete(ctx context.Context, q Querier, id string) error
}
type UserRepositoryPostges struct {
	dbConn *sql.DB
}

func (repo UserRepositoryPostges) Create(ctx context.Context, q Querier, u *model.User) (string, error) {
	query := "INSERT INTO users (email, password_hash, name, avatar_url, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, now(), now()) RETURNING id"

	lastInsertId := ""
	err := q.QueryRowContext(ctx, query, u.Email, u.PasswordHash, u.Name, u.AvatarURL, u.IsActive).Scan(&lastInsertId)

	if err != nil {
		slog.Error(ErrCrate.Error(), err.Error())
		return "", ErrCrate
	}
	return lastInsertId, nil
}

func (repo UserRepositoryPostges) GetByID(ctx context.Context, q Querier, id string) (*model.User, error) {
	query := "SELECT * FROM users WHERE id = $1"
	u := &model.User{}
	err := q.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.AvatarURL, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		slog.Error(ErrNotFound.Error(), id)
		return nil, ErrNotFound
	case err != nil:
		slog.Error(ErrQuery.Error(), err)
		return nil, ErrQuery
	}

	return u, nil
}

func (repo UserRepositoryPostges) GetByEmail(ctx context.Context, q Querier, email string) (*model.User, error) {
	query := "SELECT * FROM users WHERE email = $1"
	u := &model.User{}
	err := q.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.AvatarURL, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		slog.Error(ErrNotFound.Error(), email)
		return nil, ErrNotFound
	case err != nil:
		slog.Error(ErrQuery.Error(), err)
		return nil, ErrQuery
	}

	return u, nil
}

func (repo UserRepositoryPostges) Update(ctx context.Context, q Querier, u *model.User, id string) (string, error) {
	query := "UPDATE users SET (email, password_hash, name, avatar_url, is_active, updated_at) = ($1, $2, $3, $4, $5, now()) WHERE id = $6 RETURNING id"

	lastInsertId := ""
	err := q.QueryRowContext(ctx, query, u.Email, u.PasswordHash, u.Name, u.AvatarURL, u.IsActive, id).Scan(&lastInsertId)

	if err != nil {
		slog.Error(ErrCrate.Error(), err.Error())
		return "", ErrCrate
	}
	return lastInsertId, nil
}

func (repo UserRepositoryPostges) Delete(ctx context.Context, q Querier, id string) error {
	query := "DELETE FROM users WHERE id = $1"

	_, err := q.ExecContext(ctx, query, id)

	if err != nil {
		slog.Error(ErrCrate.Error(), err.Error())
		return nil
	}
	return nil
}

func NewUserRepo(db *sql.DB) UserRepository {
	return &UserRepositoryPostges{
		dbConn: db,
	}
}
