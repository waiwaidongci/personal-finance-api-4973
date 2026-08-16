package model

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
)

type Transaction struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	Amount      int64  `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateTransactionInput struct {
	Type        string `json:"type" binding:"required,oneof=income expense"`
	Amount      int64  `json:"amount" binding:"required,min=1"`
	Category    string `json:"category" binding:"required,min=1,max=50"`
	Description string `json:"description" binding:"max=255"`
	Date        string `json:"date" binding:"required,datetime=2006-01-02"`
}

type UpdateTransactionInput struct {
	Type        *string `json:"type" binding:"omitempty,oneof=income expense"`
	Amount      *int64  `json:"amount" binding:"omitempty,min=1"`
	Category    *string `json:"category" binding:"omitempty,min=1,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
	Date        *string `json:"date" binding:"omitempty,datetime=2006-01-02"`
}

type ListFilter struct {
	Type     string
	Month    string
	Page     int
	PageSize int
}

type ListResult struct {
	Items    []Transaction `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type MonthlySummary struct {
	Month   string `json:"month"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
	Balance int64  `json:"balance"`
}
