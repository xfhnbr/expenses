package coreService

import (
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestGetCategoriesSuccess() {
	cats := []*models.Category{
		{ID: 1, UserID: 0, DisplayName: "Продукты", IsDefault: true},
		{ID: 1000, UserID: 1, DisplayName: "Кафе", IsDefault: false},
	}
	s.storage.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)

	res, err := s.coreService.GetCategories(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), res, cats)
}
