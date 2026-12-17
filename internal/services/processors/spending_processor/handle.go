package spendingprocessor

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
)

func (p *SpendingProcessor) Handle(ctx context.Context, sp *models.Spending) error {
	_, err := p.spendingService.UpsertSpending(ctx, sp)
	return err
}
