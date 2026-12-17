package botService

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) ParseSpending(ctx context.Context, userID int64, text string) (*models.ParseSpendingResult, error) {
	if err := s.validateText(text); err != nil {
		return nil, err
	}

	result, err := s.parserClient.Classify(ctx, userID, text)
	if err != nil {
		return nil, err
	}
	if result.Status != "ok" {
		return &models.ParseSpendingResult{
			Status:  "not_classified",
			Message: "Трата не распознана",
		}, nil
	}

	spending := &models.Spending{
		SpendID:    uuid.NewString(),
		UserID:     userID,
		Name:       result.Name,
		Amount:     result.Amount,
		CategoryID: result.CategoryID,
		CreatedAt:  time.Now().Unix(),
	}
	if err := s.spendingProducer.Publish(ctx, spending); err != nil {
		return nil, err
	}

	return &models.ParseSpendingResult{
		Status:       "ok",
		Name:         result.Name,
		Amount:       result.Amount,
		CategoryID:   result.CategoryID,
		CategoryName: result.CategoryName,
		Message:      "Трата записана в категорию " + result.CategoryName,
	}, nil
}
