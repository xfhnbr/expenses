package botService

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) CreateSpending(ctx context.Context, userID int64, name string, amount float64, categoryID int64) (string, error) {
	if err := s.validateManualSpending(name, amount, categoryID); err != nil {
		return "", err
	}

	categories, err := s.coreClient.GetCategories(ctx, userID)
	if err != nil {
		return "", err
	}
	if !categoryExists(categories, categoryID) {
		return "", errors.New("категория не существует")
	}

	spending := &models.Spending{
		SpendID:    uuid.NewString(),
		UserID:     userID,
		Name:       name,
		Amount:     amount,
		CategoryID: categoryID,
		CreatedAt:  time.Now().Unix(),
	}
	if err := s.spendingProducer.Publish(ctx, spending); err != nil {
		return "", err
	}

	return spending.SpendID, nil
}
