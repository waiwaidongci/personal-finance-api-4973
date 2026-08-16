package repository_test

import (
	"context"
	"testing"

	"personal-finance-api/internal/model"
	"personal-finance-api/internal/repository"
)

func newTestRepository(t *testing.T) *repository.Repository {
	t.Helper()
	repo, err := repository.Open(":memory:")
	if err != nil {
		t.Fatalf("open repository: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	if err := repo.Migrate("../../migrations"); err != nil {
		t.Fatalf("migrate repository: %v", err)
	}
	return repo
}

func TestRepositoryCRUDAndMonthlyTotals(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepository(t)

	income, err := repo.Create(ctx, model.Transaction{
		Type:        model.TypeIncome,
		Amount:      500000,
		Category:    "salary",
		Description: "August salary",
		Date:        "2026-08-01",
	})
	if err != nil {
		t.Fatalf("create income: %v", err)
	}
	if income.ID < 1 {
		t.Fatalf("expected generated id, got %d", income.ID)
	}

	expense, err := repo.Create(ctx, model.Transaction{
		Type:        model.TypeExpense,
		Amount:      120000,
		Category:    "food",
		Description: "Groceries",
		Date:        "2026-08-03",
	})
	if err != nil {
		t.Fatalf("create expense: %v", err)
	}

	items, total, err := repo.List(ctx, model.ListFilter{Page: 1, PageSize: 20, Month: "2026-08"})
	if err != nil {
		t.Fatalf("list transactions: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected 2 transactions, got total=%d len=%d", total, len(items))
	}

	got, err := repo.GetByID(ctx, expense.ID)
	if err != nil {
		t.Fatalf("get transaction: %v", err)
	}
	if got.Amount != expense.Amount {
		t.Fatalf("expected amount %d, got %d", expense.Amount, got.Amount)
	}

	got.Amount = 130000
	got.Description = "Groceries and household items"
	updated, err := repo.Update(ctx, got)
	if err != nil {
		t.Fatalf("update transaction: %v", err)
	}
	if updated.Amount != 130000 {
		t.Fatalf("expected updated amount 130000, got %d", updated.Amount)
	}

	incomeTotal, expenseTotal, err := repo.MonthlyTotals(ctx, "2026-08")
	if err != nil {
		t.Fatalf("monthly totals: %v", err)
	}
	if incomeTotal != 500000 || expenseTotal != 130000 {
		t.Fatalf("unexpected totals income=%d expense=%d", incomeTotal, expenseTotal)
	}

	if err := repo.Delete(ctx, income.ID); err != nil {
		t.Fatalf("delete transaction: %v", err)
	}
	if _, err := repo.GetByID(ctx, income.ID); err == nil {
		t.Fatal("expected transaction not found after delete")
	}
}
