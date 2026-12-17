package parserService

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/services/parserService/mocks"
	"gotest.tools/v3/assert"
)

type ParserServiceSuite struct {
	suite.Suite
	ctx              context.Context
	cache            *mocks.Cache
	categoryProvider *mocks.CategoryProvider
	llmClient        *mocks.LLMClient
	parserService    *ParserService
}

func (s *ParserServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.cache = mocks.NewCache(s.T())
	s.categoryProvider = mocks.NewCategoryProvider(s.T())
	s.llmClient = mocks.NewLLMClient(s.T())
	s.parserService = NewParserService(s.ctx, s.cache, s.categoryProvider, s.llmClient, time.Hour, 0, 1000000)
}

func (s *ParserServiceSuite) TestClassifyCacheHit() {
	key := buildCacheKey(1, "купил яблоки за 100 рублей")
	res := &models.ClassifyResult{
		Status:       "ok",
		Name:         "яблоки",
		Amount:       100,
		CategoryID:   1,
		CategoryName: "Продукты",
	}
	b, _ := json.Marshal(res)

	s.cache.EXPECT().Get(s.ctx, key).Return(string(b), nil)

	got, err := s.parserService.Classify(s.ctx, 1, "купил яблоки за 100 рублей")

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, res)
}

func (s *ParserServiceSuite) TestClassifyCacheMissSuccess() {
	text := "купил яблоки за 100 рублей"
	key := buildCacheKey(1, text)
	categories := []*models.Category{
		{ID: 1, DisplayName: "Продукты", IsDefault: true},
	}

	s.cache.EXPECT().Get(s.ctx, key).Return("", errors.New("not found"))
	s.categoryProvider.EXPECT().GetCategories(s.ctx, int64(1)).Return(categories, nil)
	s.llmClient.EXPECT().Classify(s.ctx, text, categories).Return("яблоки", 100.0, int64(1), nil)
	s.cache.EXPECT().Set(s.ctx, key, mock.Anything, time.Hour).Return(nil)

	got, err := s.parserService.Classify(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "ok", got.Status)
	assert.Equal(s.T(), "яблоки", got.Name)
	assert.Equal(s.T(), 100.0, got.Amount)
	assert.Equal(s.T(), int64(1), got.CategoryID)
	assert.Equal(s.T(), "Продукты", got.CategoryName)
}

func (s *ParserServiceSuite) TestClassifyLLMError() {
	text := "что-то непонятное"
	key := buildCacheKey(1, text)
	categories := []*models.Category{
		{ID: 1, DisplayName: "Продукты", IsDefault: true},
	}

	s.cache.EXPECT().Get(s.ctx, key).Return("", errors.New("not found"))
	s.categoryProvider.EXPECT().GetCategories(s.ctx, int64(1)).Return(categories, nil)
	s.llmClient.EXPECT().Classify(s.ctx, text, categories).Return("", 0.0, int64(0), errors.New("llm error"))

	got, err := s.parserService.Classify(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "not_classified", got.Status)
}

func (s *ParserServiceSuite) TestClassifyInvalidCategory() {
	text := "купил яблоки за 100 рублей"
	key := buildCacheKey(1, text)
	categories := []*models.Category{
		{ID: 1, DisplayName: "Продукты", IsDefault: true},
	}

	s.cache.EXPECT().Get(s.ctx, key).Return("", errors.New("not found"))
	s.categoryProvider.EXPECT().GetCategories(s.ctx, int64(1)).Return(categories, nil)
	s.llmClient.EXPECT().Classify(s.ctx, text, categories).Return("яблоки", 100.0, int64(999), nil)

	got, err := s.parserService.Classify(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "not_classified", got.Status)
}

func (s *ParserServiceSuite) TestClassifyEmptyCategories() {
	text := "купил яблоки за 100 рублей"
	key := buildCacheKey(1, text)

	s.cache.EXPECT().Get(s.ctx, key).Return("", errors.New("not found"))
	s.categoryProvider.EXPECT().GetCategories(s.ctx, int64(1)).Return([]*models.Category{}, nil)

	got, err := s.parserService.Classify(s.ctx, 1, text)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), "not_classified", got.Status)
}

func TestParserServiceSuite(t *testing.T) {
	suite.Run(t, new(ParserServiceSuite))
}
