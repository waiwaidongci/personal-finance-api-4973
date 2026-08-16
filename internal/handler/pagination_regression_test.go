package handler_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHandlerListPagination(t *testing.T) {
	h := newTestRouter(t)

	dates := []string{"2026-08-01", "2026-08-02", "2026-08-03", "2026-08-04", "2026-08-05"}
	for i, date := range dates {
		rec := performJSON(t, h, http.MethodPost, "/api/v1/transactions", map[string]any{
			"type":     "income",
			"amount":   int64(1000 + i),
			"category": "salary",
			"date":     date,
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("create transaction %d status=%d body=%s", i+1, rec.Code, rec.Body.String())
		}
	}

	type listEnvelopeData struct {
		Items []map[string]any `json:"items"`
		Total int64            `json:"total"`
	}

	var page1 listEnvelopeData
	page1Rec := performJSON(t, h, http.MethodGet, "/api/v1/transactions?page=1&page_size=2", nil)
	if page1Rec.Code != http.StatusOK {
		t.Fatalf("page 1 status=%d body=%s", page1Rec.Code, page1Rec.Body.String())
	}
	if err := json.Unmarshal(decodeEnvelope(t, page1Rec).Data, &page1); err != nil {
		t.Fatalf("decode page 1: %v", err)
	}
	if page1.Total != 5 || len(page1.Items) != 2 {
		t.Fatalf("page 1 expected total=5 len=2, got total=%d len=%d", page1.Total, len(page1.Items))
	}

	var page2 listEnvelopeData
	page2Rec := performJSON(t, h, http.MethodGet, "/api/v1/transactions?page=2&page_size=2", nil)
	if page2Rec.Code != http.StatusOK {
		t.Fatalf("page 2 status=%d body=%s", page2Rec.Code, page2Rec.Body.String())
	}
	if err := json.Unmarshal(decodeEnvelope(t, page2Rec).Data, &page2); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if page2.Total != 5 || len(page2.Items) != 2 {
		t.Fatalf("page 2 expected total=5 len=2, got total=%d len=%d", page2.Total, len(page2.Items))
	}
}
