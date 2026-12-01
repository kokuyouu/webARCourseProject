package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"webar.local/backend/auth/domain"
)

type Users struct {
	DB *pgxpool.Pool
}

func (u Users) Create(ctx context.Context, username, passwordHash string) (domain.Identity, error) {
	row := u.DB.QueryRow(ctx, `
		INSERT INTO auth_users (username, password_hash)
		VALUES ($1, $2)
		ON CONFLICT (username) DO NOTHING
		RETURNING id::text, username`, username, passwordHash)

	var user domain.Identity
	err := row.Scan(&user.ID, &user.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Identity{}, domain.ErrUsernameTaken
	}
	return user, err
}

func (u Users) ByUsername(ctx context.Context, username string) (domain.User, error) {
	row := u.DB.QueryRow(ctx, `
		SELECT id::text, username, password_hash FROM auth_users WHERE username = $1`, username)
	var user domain.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, err
}
