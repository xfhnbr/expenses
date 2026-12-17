package botService

import (
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *BotServiceSuite) TestGetSpendings() {
	want := []*models.Spending{{SpendID: "abc", UserID: 1, Name: "яблоки", Amount: 100}}
	s.coreClient.EXPECT().GetSpendings(s.ctx, int64(1)).Return(want, nil)

	got, err := s.botService.GetSpendings(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, want)
}

func (s *BotServiceSuite) TestDeleteSpending() {
	s.coreClient.EXPECT().DeleteSpending(s.ctx, int64(1), "abc").Return(true, nil)

	ok, err := s.botService.DeleteSpending(s.ctx, 1, "abc")

	assert.NilError(s.T(), err)
	assert.Check(s.T(), ok)
}

func (s *BotServiceSuite) TestGetCategories() {
	want := []*models.Category{{ID: 1, DisplayName: "Продукты", IsDefault: true}}
	s.coreClient.EXPECT().GetCategories(s.ctx, int64(1)).Return(want, nil)

	got, err := s.botService.GetCategories(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, want)
}

func (s *BotServiceSuite) TestCreateCategory() {
	want := &models.Category{ID: 1000, UserID: 1, DisplayName: "Кафе"}
	s.coreClient.EXPECT().CreateCategory(s.ctx, int64(1), "Кафе").Return(want, nil)

	got, err := s.botService.CreateCategory(s.ctx, 1, "Кафе")

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, want)
}

func (s *BotServiceSuite) TestCreateCategoryEmptyName() {
	_, err := s.botService.CreateCategory(s.ctx, 1, "")

	assert.Check(s.T(), err != nil)
}

func (s *BotServiceSuite) TestDeleteCategory() {
	s.coreClient.EXPECT().DeleteCategory(s.ctx, int64(1), int64(1000)).Return(true, nil)

	ok, err := s.botService.DeleteCategory(s.ctx, 1, 1000)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), ok)
}

func (s *BotServiceSuite) TestGetSettings() {
	want := &models.Settings{MonthlyLimit: 5000, MonthlySpendingsSum: 100}
	s.coreClient.EXPECT().GetSettings(s.ctx, int64(1)).Return(want, nil)

	got, err := s.botService.GetSettings(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, want)
}

func (s *BotServiceSuite) TestSetMonthlyLimit() {
	s.coreClient.EXPECT().SetMonthlyLimit(s.ctx, int64(1), 5000.0).Return(true, nil)

	ok, err := s.botService.SetMonthlyLimit(s.ctx, 1, 5000)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), ok)
}

func (s *BotServiceSuite) TestSetMonthlyLimitNegative() {
	_, err := s.botService.SetMonthlyLimit(s.ctx, 1, -1)

	assert.Check(s.T(), err != nil)
}
