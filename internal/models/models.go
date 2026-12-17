package models

type Spending struct {
	SpendID      string  `json:"spend_id"`
	UserID       int64   `json:"user_id"`
	Name         string  `json:"name"`
	Amount       float64 `json:"amount"`
	CategoryID   int64   `json:"category_id"`
	CategoryName string  `json:"category_name,omitempty"`
	CreatedAt    int64   `json:"created_at"`
}

type Category struct {
	ID          int64
	UserID      int64
	DisplayName string
	IsDefault   bool
}

type Settings struct {
	MonthlyLimit        float64
	MonthlySpendingsSum float64
}

type ClassifyResult struct {
	Status       string
	Name         string
	Amount       float64
	CategoryID   int64
	CategoryName string
}

type ParseSpendingResult struct {
	Status       string
	Name         string
	Amount       float64
	CategoryID   int64
	CategoryName string
	Message      string
}
