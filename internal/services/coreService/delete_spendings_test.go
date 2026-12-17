package coreService

import (
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestDeleteSpendingSuccess() {
	s.storage.EXPECT().DeleteSpending(s.ctx, int64(1), "11111111-1111-1111-1111-111111111111").Return(true, nil)

	deleted, err := s.coreService.DeleteSpending(s.ctx, 1, "11111111-1111-1111-1111-111111111111")

	assert.NilError(s.T(), err)
	assert.Check(s.T(), deleted)
}

func (s *CoreServiceSuite) TestDeleteSpendingEmptyID() {
	deleted, err := s.coreService.DeleteSpending(s.ctx, 1, "")

	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), !deleted)
}
