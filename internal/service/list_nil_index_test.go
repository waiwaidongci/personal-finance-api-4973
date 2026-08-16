package service_test

import (
	"context"
	"testing"

	"personal-finance-api/internal/model"
)

func TestListDoesNotPanicOnCategoryIndex(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	if _, err := svc.Create(ctx, model.CreateTransactionInput{
		Type:     model.TypeIncome,
		Amount:   800000,
		Category: "salary",
		Date:     "2026-08-01",
	}); err != nil {
		t.Fatalf("seed create: %v", err)
	}

	result, err := svc.List(ctx, model.ListFilter{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list transactions: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("expected one listed transaction, got total=%d len=%d", result.Total, len(result.Items))
	}
}
