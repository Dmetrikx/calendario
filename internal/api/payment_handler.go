package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/dmetrikx/calendario/internal/payment"
)

// PaymentHandler holds HTTP handlers for payment endpoints.
type PaymentHandler struct {
	svc *payment.Service
}

func NewPaymentHandler(svc *payment.Service) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

type paymentRequest struct {
	Name        string `json:"name"`
	AmountCents int64  `json:"amount_cents"`
	AmountType  string `json:"amount_type"`
	Category    string `json:"category"`
	Frequency   string `json:"frequency"`
	AnchorDate  string `json:"anchor_date"`
	Notes       string `json:"notes"`
	Active      *bool  `json:"active"`
}

// amountType defaults empty requests to "recurring" for backward compatibility
// with older clients that don't send the field.
func (b paymentRequest) amountType() payment.AmountType {
	if b.AmountType == "" {
		return payment.AmountTypeRecurring
	}
	return payment.AmountType(b.AmountType)
}

// List handles GET /api/payments
func (h *PaymentHandler) List(w http.ResponseWriter, r *http.Request) {
	payments, err := h.svc.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, payments)
}

// Create handles POST /api/payments
func (h *PaymentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body paymentRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	anchor, err := time.Parse("2006-01-02", body.AnchorDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "anchor_date must be in YYYY-MM-DD format")
		return
	}
	p, err := h.svc.Create(r.Context(), body.Name, body.AmountCents, body.amountType(), body.Category, payment.Frequency(body.Frequency), anchor, body.Notes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// Get handles GET /api/payments/{id}
func (h *PaymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// Update handles PUT /api/payments/{id}
func (h *PaymentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body paymentRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	anchor, err := time.Parse("2006-01-02", body.AnchorDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "anchor_date must be in YYYY-MM-DD format")
		return
	}
	active := true
	if body.Active != nil {
		active = *body.Active
	}
	p, err := h.svc.Update(r.Context(), id, body.Name, body.AmountCents, body.amountType(), body.Category, payment.Frequency(body.Frequency), anchor, body.Notes, active)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// Delete handles DELETE /api/payments/{id}
func (h *PaymentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MarkPaid handles POST /api/payments/{id}/logs/{periodKey}/paid
func (h *PaymentHandler) MarkPaid(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	periodKey := chi.URLParam(r, "periodKey")

	var body struct {
		AmountPaidCents *int64 `json:"amount_paid_cents"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body) // body is optional

	log, err := h.svc.MarkPaid(r.Context(), id, periodKey, body.AmountPaidCents)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, log)
}

// MarkAutopay handles POST /api/payments/{id}/logs/{periodKey}/autopay
func (h *PaymentHandler) MarkAutopay(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	periodKey := chi.URLParam(r, "periodKey")

	var body struct {
		AmountPaidCents *int64 `json:"amount_paid_cents"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body) // body is optional

	log, err := h.svc.MarkAutopay(r.Context(), id, periodKey, body.AmountPaidCents)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, log)
}

// MarkUnpaid handles POST /api/payments/{id}/logs/{periodKey}/unpaid
func (h *PaymentHandler) MarkUnpaid(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	periodKey := chi.URLParam(r, "periodKey")

	log, err := h.svc.MarkUnpaid(r.Context(), id, periodKey)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, log)
}

// History handles GET /api/payments/{id}/logs?periods=12
func (h *PaymentHandler) History(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	periods := 12
	if v := r.URL.Query().Get("periods"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			periods = n
		}
	}
	logs, err := h.svc.History(r.Context(), id, periods)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, logs)
}
