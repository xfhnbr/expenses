package parserService

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *ParserService) Classify(ctx context.Context, userID int64, text string) (*models.ClassifyResult, error) {
	key := buildCacheKey(userID, text)

	if cached, err := s.cache.Get(ctx, key); err == nil {
		var res models.ClassifyResult
		if json.Unmarshal([]byte(cached), &res) == nil {
			return &res, nil
		}
	}

	categories, err := s.categoryProvider.GetCategories(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(categories) == 0 {
		return notClassified(), nil
	}

	log.Printf("classify: user=%d categories=%v", userID, func() []string {
		names := make([]string, 0, len(categories))
		for _, c := range categories {
			names = append(names, fmt.Sprintf("%d:%s", c.ID, c.DisplayName))
		}
		return names
	}())

	name, amount, categoryID, err := s.llmClient.Classify(ctx, text, categories)
	if err != nil {
		log.Printf("ошибка классификации llm: %v", err)
		return notClassified(), nil
	}

	categoryName, ok := validate(categories, categoryID, amount, s.minSum, s.maxSum)
	if !ok {
		log.Printf("ошибка валидации: category_id=%d amount=%v", categoryID, amount)
		return notClassified(), nil
	}

	res := &models.ClassifyResult{
		Status:       "ok",
		Name:         name,
		Amount:       amount,
		CategoryID:   categoryID,
		CategoryName: categoryName,
	}

	if b, err := json.Marshal(res); err == nil {
		_ = s.cache.Set(ctx, key, string(b), s.cacheTTL)
	}
	return res, nil
}

func notClassified() *models.ClassifyResult {
	return &models.ClassifyResult{Status: "not_classified"}
}

func buildCacheKey(userID int64, text string) string {
	h := sha256.Sum256([]byte(text))
	return fmt.Sprintf("classify:%d:%s", userID, hex.EncodeToString(h[:]))
}
