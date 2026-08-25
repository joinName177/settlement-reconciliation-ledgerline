package httpapi

import (
	"net/http"

	"example.com/settlement-reconciliation/internal/api"
)

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) {
	items, err := s.invoices.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createInvoice(w http.ResponseWriter, r *http.Request) {
	var request api.CreateInvoiceRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	invoice, err := s.invoices.Create(r.Context(), request.Invoice())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, invoice)
}

func (s *Server) recordPayment(w http.ResponseWriter, r *http.Request) {
	var request api.PaymentRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	invoice, err := s.invoices.RecordPayment(r.Context(), pathID(r), request.Amount)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, invoice)
}
