package coreService

import (
	"strings"

	"github.com/xfhnbr/expenses/internal/models"
	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestCreateCategorySuccess() {
	cat := &models.Category{ID: 1000, UserID: 1, DisplayName: "Кафе", IsDefault: false}
	s.storage.EXPECT().CreateCategory(s.ctx, int64(1), "Кафе").Return(cat, nil)

	res, err := s.coreService.CreateCategory(s.ctx, 1, "Кафе")

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), res, cat)
}

func (s *CoreServiceSuite) TestCreateCategoryEmptyName() {
	_, err := s.coreService.CreateCategory(s.ctx, 1, "")

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestCreateCategoryNameTooShort() {
	s.coreService = NewCoreService(s.ctx, s.storage, 3, 50, 0, 1000000)

	_, err := s.coreService.CreateCategory(s.ctx, 1, "ab")

	assert.Check(s.T(), err != nil)
}

func (s *CoreServiceSuite) TestCreateCategoryNameTooLong() {
	longName := strings.Repeat("a", 51)

	_, err := s.coreService.CreateCategory(s.ctx, 1, longName)

	assert.Check(s.T(), err != nil)
}
