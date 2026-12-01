package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"webar.local/backend/progress/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{pool: pool}
}

func (r Repository) Get(ctx context.Context, player domain.PlayerID) (domain.Progress, error) {
	var values []string
	err := r.pool.QueryRow(ctx, `
		SELECT completed
		FROM quest_progress
		WHERE user_id = $1::text::uuid
	`, string(player)).Scan(&values)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return domain.Progress{}, err
	}
	return domain.FromCompleted(values), nil
}

func (r Repository) Complete(ctx context.Context, player domain.PlayerID, station domain.Station) (domain.Progress, error) {
	var values []string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO quest_progress (user_id, completed)
		VALUES ($1::text::uuid, ARRAY[$2::text])
		ON CONFLICT (user_id) DO UPDATE SET
			completed = CASE
				WHEN $2::text = ANY(quest_progress.completed) THEN quest_progress.completed
				ELSE array_append(quest_progress.completed, $2::text)
			END
		RETURNING completed
	`, string(player), string(station)).Scan(&values)
	if err != nil {
		return domain.Progress{}, err
	}
	return domain.FromCompleted(values), nil
}

func (r Repository) Reset(ctx context.Context, player domain.PlayerID) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM quest_progress WHERE user_id = $1::text::uuid", string(player))
	return err
}
