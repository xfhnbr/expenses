package coreService

import (
	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestDeleteCategorySuccess() {
	cats := []*models.Category{
		{ID: 10, UserID: 1, DisplayName: "Кафе", IsDefault: false},
	}
	s.storage.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)
	s.storage.EXPECT().DeleteCategory(s.ctx, int64(1), int64(10)).Return(true, nil)

	deleted, err := s.coreService.DeleteCategory(s.ctx, 1, 10)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), deleted)
}

func (s *CoreServiceSuite) TestDeleteCategoryDefault() {
	cats := []*models.Category{
		{ID: 1, UserID: 0, DisplayName: "Продукты", IsDefault: true},
	}
	s.storage.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)

	deleted, err := s.coreService.DeleteCategory(s.ctx, 1, 1)

	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), !deleted)
}

func (s *CoreServiceSuite) TestDeleteCategoryForeign() {
	cats := []*models.Category{
		{ID: 10, UserID: 2, DisplayName: "Кафе", IsDefault: false},
	}
	s.storage.EXPECT().GetCategories(s.ctx, int64(1)).Return(cats, nil)

	deleted, err := s.coreService.DeleteCategory(s.ctx, 1, 10)

	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), !deleted)
}

func (s *CoreServiceSuite) TestDeleteCategoryNotFound() {
	s.storage.EXPECT().GetCategories(s.ctx, int64(1)).Return([]*models.Category{}, nil)

	deleted, err := s.coreService.DeleteCategory(s.ctx, 1, 10)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), !deleted)
}
