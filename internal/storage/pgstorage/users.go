package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
)

func (s *ShardedStorage) RegisterUser(ctx context.Context, userID int64) (bool, error) {
	b, pool := s.bucketAndPool(userID)
	tag, err := pool.Exec(ctx,
		`INSERT INTO `+tableIn(b, "users")+` (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
		userID)
	if err != nil {
		return false, errors.Wrapf(err, "добавление пользователя %d", userID)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *ShardedStorage) SetMonthlyLimit(ctx context.Context, userID int64, limit float64) (bool, error) {
	b, pool := s.bucketAndPool(userID)
	tag, err := pool.Exec(ctx, `
		INSERT INTO `+tableIn(b, "users")+` (user_id, monthly_limit) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET monthly_limit = EXCLUDED.monthly_limit`,
		userID, limit)
	if err != nil {
		return false, errors.Wrapf(err, "ежемесячный лимит пользователя %d: %f", userID, limit)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *ShardedStorage) GetSettings(ctx context.Context, userID int64) (*models.Settings, error) {
	b, pool := s.bucketAndPool(userID)
	var limit *float64
	var sum float64
	err := pool.QueryRow(ctx,
		`SELECT monthly_limit, monthly_spendings_sum FROM `+tableIn(b, "users")+` WHERE user_id = $1`,
		userID).Scan(&limit, &sum)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.Settings{}, nil
		}
		return nil, errors.Wrapf(err, "настройки пользователя %d", userID)
	}
	st := &models.Settings{MonthlySpendingsSum: sum}
	if limit != nil {
		st.MonthlyLimit = *limit
	}
	return st, nil
}
