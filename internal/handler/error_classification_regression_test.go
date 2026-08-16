package handler_test

import (
	"net/http"
	"testing"
)

func TestHandlerPreservesNotFoundClassification(t *testing.T) {
	h := newTestRouter(t)

	updateRec := performJSON(t, h, http.MethodPut, "/api/v1/transactions/999", map[string]any{
		"amount": 100,
	})
	if updateRec.Code != http.StatusNotFound {
		t.Fatalf("update missing transaction expected 404, got %d body=%s", updateRec.Code, updateRec.Body.String())
	}

	deleteRec := performJSON(t, h, http.MethodDelete, "/api/v1/transactions/999", nil)
	if deleteRec.Code != http.StatusNotFound {
		t.Fatalf("delete missing transaction expected 404, got %d body=%s", deleteRec.Code, deleteRec.Body.String())
	}
}
