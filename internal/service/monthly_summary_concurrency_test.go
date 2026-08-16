package service_test

import (
	"context"
	"sync"
	"testing"

	"personal-finance-api/internal/model"
)

func TestMonthlySummaryConcurrentAccess(t *testing.T) {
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

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.MonthlySummary(ctx, "2026-08"); err != nil {
				t.Errorf("monthly summary: %v", err)
			}
		}()
	}
	wg.Wait()
}
