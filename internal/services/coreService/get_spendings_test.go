package coreService

import (
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestGetSpendingsSuccess() {
	spendings := []*models.Spending{
		{
			SpendID:      "11111111-1111-1111-1111-111111111111",
			UserID:       1,
			Name:         "яблоки",
			Amount:       100,
			CategoryID:   1,
			CategoryName: "Продукты",
			CreatedAt:    1700000000,
		},
	}
	s.storage.EXPECT().GetSpendings(s.ctx, int64(1)).Return(spendings, nil)

	res, err := s.coreService.GetSpendings(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), res, spendings)
}
