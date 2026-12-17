package coreService

import (
	"errors"
	"fmt"

	"github.com/xfhnbr/expenses/internal/models"
)

func (s *CoreService) validateSpending(sp *models.Spending) error {
	if sp.SpendID == "" {
		return errors.New("spend_id не должен быть пустым")
	}
	if sp.UserID <= 0 {
		return fmt.Errorf("user_id должен быть положительным: %d", sp.UserID)
	}
	if err := s.validateName(sp.Name); err != nil {
		return err
	}
	if sp.Amount < s.minSum {
		return fmt.Errorf("Некорректная сумма траты. Сумма траты (%v) должна быть больше %v", sp.Amount, s.minSum)
	}
	if sp.Amount > s.maxSum {
		return fmt.Errorf("Некорректная сумма траты. Сумма траты (%v) должна быть меньше %v", sp.Amount, s.maxSum)
	}
	return nil
}

func (s *CoreService) validateName(name string) error {
	if len(name) < s.minNameLen {
		return fmt.Errorf("Имя не должно быть меньше %v символов", s.minNameLen)
	}
	if len(name) > s.maxNameLen {
		return fmt.Errorf("Имя не должно быть больше %v символов", s.maxNameLen)
	}
	return nil
}

func (s *CoreService) validateLimit(limit float64) error {
	if limit < 0 {
		return errors.New("Ежемесячный лимит должен быть положительным")
	}
	return nil
}

func (s *CoreService) validateSpendID(spendID string) error {
	if spendID == "" {
		return errors.New("spend_id не должен быть пустым")
	}
	return nil
}
