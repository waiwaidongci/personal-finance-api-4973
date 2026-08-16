package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"personal-finance-api/internal/handler"
	"personal-finance-api/internal/repository"
	"personal-finance-api/internal/router"
	"personal-finance-api/internal/service"
)

type responseEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	repo, err := repository.Open(":memory:")
	if err != nil {
		t.Fatalf("open repository: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	if err := repo.Migrate("../../migrations"); err != nil {
		t.Fatalf("migrate repository: %v", err)
	}

	return router.New(handler.NewHandler(service.NewService(repo)))
}

func performJSON(t *testing.T, h http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(data)
	}

	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) responseEnvelope {
	t.Helper()
	var envelope responseEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, rec.Body.String())
	}
	return envelope
}

func TestHandlerEndpoints(t *testing.T) {
	h := newTestRouter(t)
	var listData struct {
		Items []map[string]any `json:"items"`
		Total int64            `json:"total"`
	}

	incomeRec := performJSON(t, h, http.MethodPost, "/api/v1/transactions", map[string]any{
		"type":        "income",
		"amount":      500000,
		"category":    "salary",
		"description": "August salary",
		"date":        "2026-08-01",
	})
	if incomeRec.Code != http.StatusOK {
		t.Fatalf("create income status=%d body=%s", incomeRec.Code, incomeRec.Body.String())
	}
	incomeEnv := decodeEnvelope(t, incomeRec)
	if incomeEnv.Code != 0 {
		t.Fatalf("create income envelope: %+v", incomeEnv)
	}
	var income map[string]any
	if err := json.Unmarshal(incomeEnv.Data, &income); err != nil {
		t.Fatalf("decode income data: %v", err)
	}
	incomeID := int64(income["id"].(float64))

	expenseRec := performJSON(t, h, http.MethodPost, "/api/v1/transactions", map[string]any{
		"type":        "expense",
		"amount":      120000,
		"category":    "food",
		"description": "Groceries",
		"date":        "2026-08-03",
	})
	if expenseRec.Code != http.StatusOK {
		t.Fatalf("create expense status=%d body=%s", expenseRec.Code, expenseRec.Body.String())
	}
	var expense map[string]any
	if err := json.Unmarshal(decodeEnvelope(t, expenseRec).Data, &expense); err != nil {
		t.Fatalf("decode expense data: %v", err)
	}
	expenseID := int64(expense["id"].(float64))

	listRec := performJSON(t, h, http.MethodGet, "/api/v1/transactions?month=2026-08", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	listEnv := decodeEnvelope(t, listRec)
	if err := json.Unmarshal(listEnv.Data, &listData); err != nil {
		t.Fatalf("decode list data: %v", err)
	}
	if listData.Total != 2 || len(listData.Items) != 2 {
		t.Fatalf("expected 2 listed transactions, got total=%d len=%d", listData.Total, len(listData.Items))
	}

	summaryRec := performJSON(t, h, http.MethodGet, "/api/v1/summary/monthly?month=2026-08", nil)
	if summaryRec.Code != http.StatusOK {
		t.Fatalf("summary status=%d body=%s", summaryRec.Code, summaryRec.Body.String())
	}
	summaryEnv := decodeEnvelope(t, summaryRec)
	var summaryData struct {
		Income  int64 `json:"income"`
		Expense int64 `json:"expense"`
		Balance int64 `json:"balance"`
	}
	if err := json.Unmarshal(summaryEnv.Data, &summaryData); err != nil {
		t.Fatalf("decode summary data: %v", err)
	}
	if summaryData.Income != 500000 || summaryData.Expense != 120000 || summaryData.Balance != 380000 {
		t.Fatalf("unexpected summary: %+v", summaryData)
	}

	updateRec := performJSON(t, h, http.MethodPut, "/api/v1/transactions/"+formatID(expenseID), map[string]any{
		"amount":      130000,
		"description": "Groceries and household items",
	})
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updateRec.Code, updateRec.Body.String())
	}
	updateEnv := decodeEnvelope(t, updateRec)
	var updated map[string]any
	if err := json.Unmarshal(updateEnv.Data, &updated); err != nil {
		t.Fatalf("decode updated data: %v", err)
	}
	if updated["amount"].(float64) != 130000 {
		t.Fatalf("expected updated amount 130000, got %v", updated["amount"])
	}

	deleteRec := performJSON(t, h, http.MethodDelete, "/api/v1/transactions/"+formatID(expenseID), nil)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteRec.Code, deleteRec.Body.String())
	}

	listRec = performJSON(t, h, http.MethodGet, "/api/v1/transactions", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list after delete status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if err := json.Unmarshal(decodeEnvelope(t, listRec).Data, &listData); err != nil {
		t.Fatalf("decode list after delete: %v", err)
	}
	if listData.Total != 1 {
		t.Fatalf("expected 1 remaining transaction, got %d", listData.Total)
	}

	deleteAgainRec := performJSON(t, h, http.MethodDelete, "/api/v1/transactions/"+formatID(expenseID), nil)
	if deleteAgainRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on second delete, got %d body=%s", deleteAgainRec.Code, deleteAgainRec.Body.String())
	}

	_ = incomeID
}

func TestHandlerValidationErrorIsClear(t *testing.T) {
	h := newTestRouter(t)

	rec := performJSON(t, h, http.MethodPost, "/api/v1/transactions", map[string]any{
		"type":     "income",
		"amount":   0,
		"category": "salary",
		"date":     "2026-08-01",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env.Code != 40000 || env.Message == "" {
		t.Fatalf("expected clear validation error, got %+v", env)
	}
}

func formatID(id int64) string {
	return fmt.Sprintf("%d", id)
}
