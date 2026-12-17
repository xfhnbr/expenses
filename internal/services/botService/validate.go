package botService

import (
	"errors"
	"fmt"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *BotService) validateText(text string) error {
	if text == "" {
		return errors.New("text is empty")
	}
	if len(text) > s.maxQueryLen {
		return fmt.Errorf("text is too long: %d > %d", len(text), s.maxQueryLen)
	}
	return nil
}

func (s *BotService) validateName(name string) error {
	if name == "" {
		return errors.New("name is empty")
	}
	if len(name) < s.minNameLen {
		return errors.New("name is too short")
	}
	if len(name) > s.maxNameLen {
		return errors.New("name is too long")
	}
	return nil
}

func (s *BotService) validateManualSpending(name string, amount float64, categoryID int64) error {
	if err := s.validateName(name); err != nil {
		return err
	}
	if amount < s.minSum || amount > s.maxSum {
		return errors.New("amount out of range")
	}
	if categoryID <= 0 {
		return errors.New("category_id must be positive")
	}
	return nil
}

func (s *BotService) validateLimit(limit float64) error {
	if limit < 0 {
		return errors.New("monthly limit must be non-negative")
	}
	return nil
}

func categoryExists(categories []*models.Category, categoryID int64) bool {
	for _, c := range categories {
		if c.ID == categoryID {
			return true
		}
	}
	return false
}
