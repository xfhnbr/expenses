package parserService

import "github.com/xfhnbr/expenses/internal/models"

func validate(categories []*models.Category, categoryID int64, amount, minSum, maxSum float64) (string, bool) {
	if amount < minSum || amount > maxSum {
		return "", false
	}
	for _, c := range categories {
		if c.ID == categoryID {
			return c.DisplayName, true
		}
	}
	return "", false
}
