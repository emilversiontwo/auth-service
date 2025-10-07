package repository

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/emilversiontwo/auth-service/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, q Querier, u *model.User) (string, error)
	GetByID(ctx context.Context, q Querier, id string) (*model.User, error)
	GetByEmail(ctx context.Context, q Querier, email string) (*model.User, error)
	Update(ctx context.Context, q Querier, u *model.User) error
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
	//TODO implement me
	panic("implement me")
}

func (repo UserRepositoryPostges) GetByEmail(ctx context.Context, q Querier, email string) (*model.User, error) {
	//TODO implement me
	panic("implement me")
}

func (repo UserRepositoryPostges) Update(ctx context.Context, q Querier, u *model.User) error {
	//TODO implement me
	panic("implement me")
}

func (repo UserRepositoryPostges) Delete(ctx context.Context, q Querier, id string) error {
	//TODO implement me
	panic("implement me")
}

func NewUserRepo(db *sql.DB) UserRepository {
	return &UserRepositoryPostges{
		dbConn: db,
	}
}
