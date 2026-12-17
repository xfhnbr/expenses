package bootstrap

import (
	"github.com/xfhnbr/expenses/internal/services/coreService"
	spendingprocessor "github.com/xfhnbr/expenses/internal/services/processors/spending_processor"
)

func InitSpendingProcessor(coreService *coreService.CoreService) *spendingprocessor.SpendingProcessor {
	return spendingprocessor.NewSpendingProcessor(coreService)
}
