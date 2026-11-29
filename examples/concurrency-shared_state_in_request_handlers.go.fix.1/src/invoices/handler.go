package invoices

import (
	"encoding/json"
	"errors"
	"net/http"
)

type summary struct {
	Tenant   string `json:"tenant"`
	Customer string `json:"customer"`
	Currency string `json:"currency"`
	Count    int    `json:"count"`
	Total    string `json:"total"`
}

// Handler serves GET /invoices?customer=ID for the tenant named in the
// X-Tenant header. One Handler is shared by all requests.
type Handler struct {
	store Store
	cfg   Config
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tenant := r.Header.Get("X-Tenant")
	customer := r.URL.Query().Get("customer")
	if tenant == "" || customer == "" {
		http.Error(w, "tenant and customer are required", http.StatusBadRequest)
		return
	}

	cfg, err := h.store.Config(r.Context(), tenant)
	if errors.Is(err, ErrUnknownTenant) {
		http.Error(w, "unknown tenant", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.cfg = cfg

	list, err := h.store.Invoices(r.Context(), tenant, customer)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.summarize(tenant, customer, list))
}

func (h *Handler) summarize(tenant, customer string, list []Invoice) summary {
	var total int64
	for _, inv := range list {
		total += inv.Cents
	}
	return summary{
		Tenant:   tenant,
		Customer: customer,
		Currency: h.cfg.Currency,
		Count:    len(list),
		Total:    FormatMoney(total, h.cfg),
	}
}
