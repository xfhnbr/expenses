package coreService

import (
	"context"
	"errors"
)

func (s *CoreService) DeleteCategory(ctx context.Context, userID, categoryID int64) (bool, error) {
	categories, err := s.storage.GetCategories(ctx, userID)
	if err != nil {
		return false, err
	}

	for _, c := range categories {
		if c.ID != categoryID {
			continue
		}
		if c.IsDefault {
			return false, errors.New("Нельзя удалить стандартную категорию")
		}
		if c.UserID != userID {
			return false, errors.New("Нельзя удалить категорию другого пользователя")
		}
		return s.storage.DeleteCategory(ctx, userID, categoryID)
	}

	return false, nil
}
