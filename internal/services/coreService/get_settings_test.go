package coreService

import (
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestGetSettingsSuccess() {
	settings := &models.Settings{
		MonthlyLimit:        5000,
		MonthlySpendingsSum: 100,
	}
	s.storage.EXPECT().GetSettings(s.ctx, int64(1)).Return(settings, nil)

	res, err := s.coreService.GetSettings(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), res, settings)
}
