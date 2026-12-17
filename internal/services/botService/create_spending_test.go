package botService

import (
	"github.com/stretchr/testify/mock"
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *BotServiceSuite) TestCreateSpendingSuccess() {
	cats := []*models.Category{{ID: 1, DisplayName: "Продукты", IsDefault: true}}
	s.coreClient.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)
	s.spendingProducer.EXPECT().Publish(s.ctx, mock.Anything).Return(nil)

	spendID, err := s.botService.CreateSpending(s.ctx, 1, "яблоки", 100, 1)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), spendID != "")
}

func (s *BotServiceSuite) TestCreateSpendingCategoryNotFound() {
	cats := []*models.Category{{ID: 1, DisplayName: "Продукты", IsDefault: true}}
	s.coreClient.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)

	_, err := s.botService.CreateSpending(s.ctx, 1, "яблоки", 100, 999)

	assert.Check(s.T(), err != nil)
}

func (s *BotServiceSuite) TestCreateSpendingValidationErrors() {
	_, err := s.botService.CreateSpending(s.ctx, 1, "", 100, 1)
	assert.Check(s.T(), err != nil)

	_, err = s.botService.CreateSpending(s.ctx, 1, "яблоки", -1, 1)
	assert.Check(s.T(), err != nil)

	_, err = s.botService.CreateSpending(s.ctx, 1, "яблоки", 100, 0)
	assert.Check(s.T(), err != nil)
}
