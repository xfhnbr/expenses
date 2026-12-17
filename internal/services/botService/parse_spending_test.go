package botService

import (
	"github.com/stretchr/testify/mock"
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *BotServiceSuite) TestParseSpendingSuccess() {
	text := "купил яблоки за 100 рублей"
	result := &models.ClassifyResult{
		Status:       "ok",
		Name:         "яблоки",
		Amount:       100,
		CategoryID:   1,
		CategoryName: "Продукты",
	}
	s.parserClient.EXPECT().Classify(s.ctx, int64(1), text).Return(result, nil)
	s.spendingProducer.EXPECT().Publish(s.ctx, mock.Anything).Return(nil)

	got, err := s.botService.ParseSpending(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "ok", got.Status)
	assert.Equal(s.T(), "яблоки", got.Name)
	assert.Equal(s.T(), 100.0, got.Amount)
	assert.Equal(s.T(), int64(1), got.CategoryID)
	assert.Equal(s.T(), "Продукты", got.CategoryName)
}

func (s *BotServiceSuite) TestParseSpendingNotClassified() {
	text := "привет"
	result := &models.ClassifyResult{Status: "not_classified"}
	s.parserClient.EXPECT().Classify(s.ctx, int64(1), text).Return(result, nil)

	got, err := s.botService.ParseSpending(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "not_classified", got.Status)
}

func (s *BotServiceSuite) TestParseSpendingEmptyText() {
	_, err := s.botService.ParseSpending(s.ctx, 1, "")

	assert.Check(s.T(), err != nil)
}

func (s *BotServiceSuite) TestParseSpendingTextTooLong() {
	text := string(make([]byte, 101))
	_, err := s.botService.ParseSpending(s.ctx, 1, text)

	assert.Check(s.T(), err != nil)
}
