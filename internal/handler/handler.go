package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"personal-finance-api/internal/model"
	"personal-finance-api/internal/repository"
	"personal-finance-api/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c *gin.Context) {
	var input model.CreateTransactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, http.StatusBadRequest, CodeBadRequest, "invalid request: "+err.Error())
		return
	}

	txn, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	respondOK(c, txn)
}

func (h *Handler) List(c *gin.Context) {
	var query struct {
		Type     string `form:"type"`
		Month    string `form:"month"`
		Page     int    `form:"page"`
		PageSize int    `form:"page_size"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		respondError(c, http.StatusBadRequest, CodeBadRequest, "invalid query: "+err.Error())
		return
	}

	result, err := h.svc.List(c.Request.Context(), model.ListFilter{
		Type:     query.Type,
		Month:    query.Month,
		Page:     query.Page,
		PageSize: query.PageSize,
	})
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	respondOK(c, result)
}

func (h *Handler) MonthlySummary(c *gin.Context) {
	month := c.DefaultQuery("month", time.Now().Format("2006-01"))
	summary, err := h.svc.MonthlySummary(c.Request.Context(), month)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	respondOK(c, summary)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		respondError(c, http.StatusBadRequest, CodeBadRequest, "invalid id")
		return
	}

	var input model.UpdateTransactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, http.StatusBadRequest, CodeBadRequest, "invalid request: "+err.Error())
		return
	}

	txn, err := h.svc.Update(c.Request.Context(), id, input)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	respondOK(c, txn)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		respondError(c, http.StatusBadRequest, CodeBadRequest, "invalid id")
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		h.handleServiceError(c, err)
		return
	}
	respondOK(c, gin.H{"id": id})
}

func (h *Handler) Health(c *gin.Context) {
	respondOK(c, gin.H{"status": "ok"})
}

func (h *Handler) handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrTransactionNotFound):
		respondError(c, http.StatusNotFound, CodeNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidType),
		errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, service.ErrInvalidCategory),
		errors.Is(err, service.ErrInvalidDescription),
		errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrInvalidMonth),
		errors.Is(err, service.ErrNoFieldsToUpdate):
		respondError(c, http.StatusBadRequest, CodeBadRequest, err.Error())
	default:
		respondError(c, http.StatusInternalServerError, CodeInternalError, "internal server error")
	}
}
