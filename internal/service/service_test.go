package service_test

import (
	"context"
	"errors"
	"testing"

	"personal-finance-api/internal/model"
	"personal-finance-api/internal/repository"
	"personal-finance-api/internal/service"
)

func newTestService(t *testing.T) *service.Service {
	t.Helper()
	repo, err := repository.Open(":memory:")
	if err != nil {
		t.Fatalf("open repository: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	if err := repo.Migrate("../../migrations"); err != nil {
		t.Fatalf("migrate repository: %v", err)
	}
	return service.NewService(repo)
}

func TestServiceMonthlySummaryAndPartialUpdate(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	_, err := svc.Create(ctx, model.CreateTransactionInput{
		Type:     model.TypeIncome,
		Amount:   800000,
		Category: "salary",
		Date:     "2026-08-01",
	})
	if err != nil {
		t.Fatalf("create income: %v", err)
	}

	expense, err := svc.Create(ctx, model.CreateTransactionInput{
		Type:     model.TypeExpense,
		Amount:   250000,
		Category: "rent",
		Date:     "2026-08-02",
	})
	if err != nil {
		t.Fatalf("create expense: %v", err)
	}

	summary, err := svc.MonthlySummary(ctx, "2026-08")
	if err != nil {
		t.Fatalf("monthly summary: %v", err)
	}
	if summary.Income != 800000 || summary.Expense != 250000 || summary.Balance != 550000 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	amount := int64(260000)
	updated, err := svc.Update(ctx, expense.ID, model.UpdateTransactionInput{
		Amount: &amount,
	})
	if err != nil {
		t.Fatalf("update transaction: %v", err)
	}
	if updated.Amount != 260000 || updated.Category != "rent" {
		t.Fatalf("unexpected updated transaction: %+v", updated)
	}

	if err := svc.Delete(ctx, expense.ID); err != nil {
		t.Fatalf("delete transaction: %v", err)
	}
	if err := svc.Delete(ctx, expense.ID); !errors.Is(err, repository.ErrTransactionNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestServiceRejectsInvalidCreate(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	_, err := svc.Create(ctx, model.CreateTransactionInput{
		Type:     "transfer",
		Amount:   100,
		Category: "other",
		Date:     "2026-08-01",
	})
	if !errors.Is(err, service.ErrInvalidType) {
		t.Fatalf("expected invalid type error, got %v", err)
	}
}
