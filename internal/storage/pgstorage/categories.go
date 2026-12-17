package pgstorage

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
)

func (s *ShardedStorage) GetCategories(ctx context.Context, userID int64) ([]*models.Category, error) {
	b, pool := s.bucketAndPool(userID)
	rows, err := pool.Query(ctx, `
		SELECT id, user_id, display_name, is_default
		FROM `+tableIn(b, "categories")+`
		WHERE user_id IN (0, $1)
		ORDER BY id`,
		userID)
	if err != nil {
		return nil, errors.Wrapf(err, "категории пользователя %d", userID)
	}
	defer rows.Close()

	var res []*models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.UserID, &c.DisplayName, &c.IsDefault); err != nil {
			return nil, errors.Wrap(err, "ошибка парсинга категорий")
		}
		res = append(res, &c)
	}

	return res, nil
}

func (s *ShardedStorage) CreateCategory(ctx context.Context, userID int64, displayName string) (*models.Category, error) {
	b, pool := s.bucketAndPool(userID)
	var c models.Category
	err := pool.QueryRow(ctx, `
		INSERT INTO `+tableIn(b, "categories")+` (user_id, display_name, is_default)
		VALUES ($1, $2, false)
		RETURNING id, user_id, display_name, is_default`,
		userID, displayName).Scan(&c.ID, &c.UserID, &c.DisplayName, &c.IsDefault)
	if err != nil {
		return nil, errors.Wrapf(err, "ошибка создания категории пользователь %d название %s", userID, displayName)
	}
	return &c, nil
}

func (s *ShardedStorage) DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error) {
	b, pool := s.bucketAndPool(userID)
	tag, err := pool.Exec(ctx, `
		DELETE FROM `+tableIn(b, "categories")+`
		WHERE id = $1 AND user_id = $2 AND is_default = false`,
		categoryID, userID)
	if err != nil {
		return false, errors.Wrapf(err, "ошибка удаления категории пользователя %d cat_id %d", userID, categoryID)
	}
	return tag.RowsAffected() > 0, nil
}
