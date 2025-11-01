package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/emilversiontwo/auth-service/internal/model"
)

type TokenRepository interface {
	SaveRefreshToken(ctx context.Context, token *model.RefreshToken) error
	GetRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
	RevokeAllForUser(ctx context.Context, userID string) (int64, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

type tokenRepositoryPostges struct {
	dbConn *sql.DB
}

func (t tokenRepositoryPostges) SaveRefreshToken(ctx context.Context, token *model.RefreshToken) error {
	q := `INSERT INTO refresh_tokens (token, user_id, expires_at, revoked, created_at) VALUES ($1, $2, $3, $4, now())`
	_, err := t.dbConn.ExecContext(ctx, q, token.TokenHash, token.UserID, token.ExpiresAt, token.Revoked)
	return err
}

func (t tokenRepositoryPostges) GetRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	q := `SELECT token, user_id, expires_at, revoked, created_at FROM refresh_tokens WHERE token = $1`
	tokenModel := &model.RefreshToken{}
	row := t.dbConn.QueryRowContext(ctx, q, token)
	if err := row.Scan(&tokenModel.TokenHash, &tokenModel.UserID, &tokenModel.ExpiresAt, &tokenModel.Revoked, &tokenModel.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return tokenModel, nil
}

func (t tokenRepositoryPostges) RevokeRefreshToken(ctx context.Context, token string) error {
	q := `UPDATE refresh_tokens SET revoked = true WHERE token = $1`
	res, err := t.dbConn.ExecContext(ctx, q, token)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (t tokenRepositoryPostges) RevokeAllForUser(ctx context.Context, userID string) (int64, error) {
	q := `UPDATE refresh_tokens SET revoked = true WHERE user_id = $1 AND revoked = false`
	res, err := t.dbConn.ExecContext(ctx, q, userID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (t tokenRepositoryPostges) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	q := `DELETE FROM refresh_tokens WHERE expires_at < $1`
	res, err := t.dbConn.ExecContext(ctx, q, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func NewTokenRepository(dbConn *sql.DB) TokenRepository {
	return tokenRepositoryPostges{
		dbConn: dbConn,
	}
}
