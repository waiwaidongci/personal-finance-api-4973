package service_test

import (
	"context"
	"errors"
	"testing"

	"personal-finance-api/internal/model"
)

func TestServicePropagatesCanceledContext(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	created, err := svc.Create(ctx, model.CreateTransactionInput{
		Type:     model.TypeIncome,
		Amount:   800000,
		Category: "salary",
		Date:     "2026-08-01",
	})
	if err != nil {
		t.Fatalf("seed create: %v", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := svc.Create(canceled, model.CreateTransactionInput{
		Type:     model.TypeExpense,
		Amount:   100,
		Category: "food",
		Date:     "2026-08-02",
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create did not propagate cancellation, got %v", err)
	}

	if _, err := svc.List(canceled, model.ListFilter{Page: 1, PageSize: 20}); !errors.Is(err, context.Canceled) {
		t.Fatalf("List did not propagate cancellation, got %v", err)
	}

	if _, err := svc.MonthlySummary(canceled, "2026-08"); !errors.Is(err, context.Canceled) {
		t.Fatalf("MonthlySummary did not propagate cancellation, got %v", err)
	}

	amount := int64(100)
	if _, err := svc.Update(canceled, created.ID, model.UpdateTransactionInput{Amount: &amount}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Update did not propagate cancellation, got %v", err)
	}

	if err := svc.Delete(canceled, created.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete did not propagate cancellation, got %v", err)
	}
}
