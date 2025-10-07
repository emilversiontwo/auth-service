package model

import "time"

type RefreshToken struct {
	TokenHash string    `db:"token_hash"` // хранить хэш токена предпочтительнее
	UserID    string    `db:"user_id"`
	ExpiresAt time.Time `db:"expires_at"`
	Revoked   bool      `db:"revoked"`
	CreatedAt time.Time `db:"created_at"`
}
