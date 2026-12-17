package coreService

import (
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestSetMonthlyLimitSuccess() {
	s.storage.EXPECT().SetMonthlyLimit(s.ctx, int64(1), float64(5000)).Return(true, nil)

	updated, err := s.coreService.SetMonthlyLimit(s.ctx, 1, 5000)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), updated)
}

func (s *CoreServiceSuite) TestSetMonthlyLimitNegative() {
	updated, err := s.coreService.SetMonthlyLimit(s.ctx, 1, -1)

	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), !updated)
}
