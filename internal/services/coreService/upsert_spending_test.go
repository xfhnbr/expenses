package coreService

import (
	"strings"

	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestUpsertSpendingSuccess() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     1,
		Name:       "яблоки",
		Amount:     100,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}
	s.storage.EXPECT().UpsertSpending(s.ctx, sp).Return(true, nil)

	ok, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), ok)
}

func (s *CoreServiceSuite) TestUpsertSpendingEmptyID() {
	sp := &models.Spending{
		SpendID:    "",
		UserID:     1,
		Name:       "яблоки",
		Amount:     100,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestUpsertSpendingInvalidUserID() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     0,
		Name:       "яблоки",
		Amount:     100,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestUpsertSpendingNameTooShort() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     1,
		Name:       "",
		Amount:     100,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestUpsertSpendingNameTooLong() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     1,
		Name:       strings.Repeat("a", 51),
		Amount:     100,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestUpsertSpendingAmountNegative() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     1,
		Name:       "яблоки",
		Amount:     -1,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestUpsertSpendingAmountTooBig() {
	sp := &models.Spending{
		SpendID:    "11111111-1111-1111-1111-111111111111",
		UserID:     1,
		Name:       "яблоки",
		Amount:     1000001,
		CategoryID: 1,
		CreatedAt:  1700000000,
	}

	_, err := s.coreService.UpsertSpending(s.ctx, sp)

	assert.Check(s.T(), err != nil)
}
