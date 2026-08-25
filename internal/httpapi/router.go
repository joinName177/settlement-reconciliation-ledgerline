package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"example.com/settlement-reconciliation/internal/metrics"
	"example.com/settlement-reconciliation/internal/service"
)

type Server struct {
	partners        *service.PartnerService
	settlements     *service.SettlementService
	invoices        *service.InvoiceService
	reconciliations *service.ReconciliationService
	reports         *service.ReportService
	audits          *service.AuditService
	metrics         *metrics.Metrics
}

func NewServer(
	partners *service.PartnerService,
	settlements *service.SettlementService,
	invoices *service.InvoiceService,
	reconciliations *service.ReconciliationService,
	reports *service.ReportService,
	audits *service.AuditService,
	m *metrics.Metrics,
) *Server {
	return &Server{
		partners:        partners,
		settlements:     settlements,
		invoices:        invoices,
		reconciliations: reconciliations,
		reports:         reports,
		audits:          audits,
		metrics:         m,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /metrics", s.metrics.Handler)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.HandleFunc("GET /api/partners", s.listPartners)
	mux.HandleFunc("POST /api/partners", s.createPartner)
	mux.HandleFunc("GET /api/batches", s.listBatches)
	mux.HandleFunc("POST /api/batches", s.createBatch)
	mux.HandleFunc("POST /api/batches/{id}/submit", s.submitBatch)
	mux.HandleFunc("GET /api/invoices", s.listInvoices)
	mux.HandleFunc("POST /api/invoices", s.createInvoice)
	mux.HandleFunc("POST /api/invoices/{id}/payments", s.recordPayment)
	mux.HandleFunc("GET /api/reconciliations", s.listReconciliations)
	mux.HandleFunc("POST /api/reconciliations", s.reconcile)
	mux.HandleFunc("GET /api/audits", s.listAudits)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	return withLogging(mux, s.metrics)
}

func decodeJSON(r *http.Request, destination any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, service.ErrInvalidRequest):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrAlreadyReconciled):
		status = http.StatusConflict
	case errors.Is(err, service.ErrReconciliationReview):
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func pathID(r *http.Request) string {
	return strings.TrimSpace(r.PathValue("id"))
}
