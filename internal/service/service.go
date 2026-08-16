package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"personal-finance-api/internal/model"
	"personal-finance-api/internal/repository"
)

var (
	ErrInvalidType        = errors.New("type must be income or expense")
	ErrInvalidAmount      = errors.New("amount must be greater than zero")
	ErrInvalidCategory    = errors.New("category must be between 1 and 50 characters")
	ErrInvalidDescription = errors.New("description must be at most 255 characters")
	ErrInvalidDate        = errors.New("date must use YYYY-MM-DD format")
	ErrInvalidMonth       = errors.New("month must use YYYY-MM format")
	ErrNoFieldsToUpdate   = errors.New("at least one field must be provided")
)

type Service struct {
	repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input model.CreateTransactionInput) (model.Transaction, error) {
	txn := model.Transaction{
		Type:        strings.TrimSpace(input.Type),
		Amount:      input.Amount,
		Category:    strings.TrimSpace(input.Category),
		Description: strings.TrimSpace(input.Description),
		Date:        strings.TrimSpace(input.Date),
	}
	if err := validateCreate(txn); err != nil {
		return model.Transaction{}, err
	}
	txn, err := s.repo.Create(ctx, txn)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("create transaction: %w", err)
	}
	return txn, nil
}

func (s *Service) List(ctx context.Context, filter model.ListFilter) (model.ListResult, error) {
	if filter.Type != "" {
		if err := validateType(filter.Type); err != nil {
			return model.ListResult{}, err
		}
	}
	if filter.Month != "" {
		if err := validateMonth(filter.Month); err != nil {
			return model.ListResult{}, err
		}
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return model.ListResult{}, fmt.Errorf("list transactions: %w", err)
	}

	return model.ListResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *Service) MonthlySummary(ctx context.Context, month string) (model.MonthlySummary, error) {
	month = strings.TrimSpace(month)
	if err := validateMonth(month); err != nil {
		return model.MonthlySummary{}, err
	}

	income, expense, err := s.repo.MonthlyTotals(ctx, month)
	if err != nil {
		return model.MonthlySummary{}, fmt.Errorf("query monthly summary: %w", err)
	}

	return model.MonthlySummary{
		Month:   month,
		Income:  income,
		Expense: expense,
		Balance: income - expense,
	}, nil
}

func (s *Service) Update(ctx context.Context, id int64, input model.UpdateTransactionInput) (model.Transaction, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("get transaction: %w", err)
	}

	hasField := false
	if input.Type != nil {
		current.Type = strings.TrimSpace(*input.Type)
		hasField = true
	}
	if input.Amount != nil {
		current.Amount = *input.Amount
		hasField = true
	}
	if input.Category != nil {
		current.Category = strings.TrimSpace(*input.Category)
		hasField = true
	}
	if input.Description != nil {
		current.Description = strings.TrimSpace(*input.Description)
		hasField = true
	}
	if input.Date != nil {
		current.Date = strings.TrimSpace(*input.Date)
		hasField = true
	}
	if !hasField {
		return model.Transaction{}, ErrNoFieldsToUpdate
	}
	if err := validateCreate(current); err != nil {
		return model.Transaction{}, err
	}

	updated, err := s.repo.Update(ctx, current)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("update transaction: %w", err)
	}
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	return nil
}

func validateCreate(txn model.Transaction) error {
	if err := validateType(txn.Type); err != nil {
		return err
	}
	if err := validateAmount(txn.Amount); err != nil {
		return err
	}
	if err := validateCategory(txn.Category); err != nil {
		return err
	}
	if err := validateDescription(txn.Description); err != nil {
		return err
	}
	return validateDate(txn.Date)
}

func validateType(value string) error {
	if value != model.TypeIncome && value != model.TypeExpense {
		return ErrInvalidType
	}
	return nil
}

func validateAmount(value int64) error {
	if value <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

func validateCategory(value string) error {
	length := utf8.RuneCountInString(value)
	if length < 1 || length > 50 {
		return ErrInvalidCategory
	}
	return nil
}

func validateDescription(value string) error {
	if utf8.RuneCountInString(value) > 255 {
		return ErrInvalidDescription
	}
	return nil
}

func validateDate(value string) error {
	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return ErrInvalidDate
	}
	return nil
}

func validateMonth(value string) error {
	_, err := time.Parse("2006-01", value)
	if err != nil {
		return ErrInvalidMonth
	}
	return nil
}
