package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
)

func (s *ShardedStorage) UpsertSpending(ctx context.Context, sp *models.Spending) (bool, error) {
	b, pool := s.bucketAndPool(sp.UserID)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, errors.Wrap(err, "upsert_spending: соединение с pg")
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO `+tableIn(b, "users")+` (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
		sp.UserID)
	if err != nil {
		return false, errors.Wrap(err, "upsert_spending: добавление пользователя")
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO `+tableIn(b, "spendings")+` (spend_id, user_id, name, amount, category_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (spend_id) DO NOTHING`,
		sp.SpendID, sp.UserID, sp.Name, sp.Amount, sp.CategoryID, sp.CreatedAt)
	if err != nil {
		return false, errors.Wrap(err, "upsert_spending: добавление траты")
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}

	_, err = tx.Exec(ctx,
		`UPDATE `+tableIn(b, "users")+` SET monthly_spendings_sum = monthly_spendings_sum + $1 WHERE user_id = $2`,
		sp.Amount, sp.UserID)
	if err != nil {
		return false, errors.Wrap(err, "upsert_spending: обновление трат пользователя за месяц")
	}

	if err := tx.Commit(ctx); err != nil {
		return false, errors.Wrap(err, "upsert_spending: коммит")
	}
	return true, nil
}

func (s *ShardedStorage) GetSpendings(ctx context.Context, userID int64) ([]*models.Spending, error) {
	b, pool := s.bucketAndPool(userID)
	rows, err := pool.Query(ctx, `
		SELECT s.spend_id::text, s.user_id, s.name, s.amount, s.category_id,
		       COALESCE(c.display_name, ''), s.created_at
		FROM `+tableIn(b, "spendings")+` s
		LEFT JOIN `+tableIn(b, "categories")+` c ON c.id = s.category_id
		WHERE s.user_id = $1
		ORDER BY s.created_at DESC`,
		userID)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения трат")
	}
	defer rows.Close()

	var res []*models.Spending
	for rows.Next() {
		var sp models.Spending
		if err := rows.Scan(&sp.SpendID, &sp.UserID, &sp.Name, &sp.Amount,
			&sp.CategoryID, &sp.CategoryName, &sp.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "ошибка парсинга трат")
		}
		res = append(res, &sp)
	}

	return res, nil
}

func (s *ShardedStorage) DeleteSpending(ctx context.Context, userID int64, spendID string) (bool, error) {
	b, pool := s.bucketAndPool(userID)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, errors.Wrap(err, "del_spend: соединение с pg")
	}
	defer tx.Rollback(ctx)

	var amount float64
	err = tx.QueryRow(ctx, `SELECT amount FROM `+tableIn(b, "spendings")+` WHERE spend_id = $1 AND user_id = $2`,
		spendID, userID).Scan(&amount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, errors.Wrapf(err, "del_spend: ошибка при поиске траты юзер %d spend_id %s", userID, spendID)
	}

	_, err = tx.Exec(ctx, `DELETE FROM `+tableIn(b, "spendings")+` WHERE spend_id = $1 AND user_id = $2`, spendID, userID)
	if err != nil {
		return false, errors.Wrapf(err, "del_spend: удаление траты %s пользователя %d", spendID, userID)
	}

	_, err = tx.Exec(ctx,
		`UPDATE `+tableIn(b, "users")+` SET monthly_spendings_sum = GREATEST(monthly_spendings_sum - $1, 0) WHERE user_id = $2`,
		amount, userID)
	if err != nil {
		return false, errors.Wrapf(err, "del_spend: обновление суммы пользователя %d", userID)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, errors.Wrap(err, "del_spend: коммит")
	}
	return true, nil
}
