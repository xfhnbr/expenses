package spendingprocessor

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

type spendingService interface {
	UpsertSpending(ctx context.Context, sp *models.Spending) (bool, error)
}

type SpendingProcessor struct {
	spendingService spendingService
}

func NewSpendingProcessor(spendingService spendingService) *SpendingProcessor {
	return &SpendingProcessor{
		spendingService: spendingService,
	}
}
