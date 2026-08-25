package httpapi

import (
	"net/http"

	"example.com/settlement-reconciliation/internal/api"
)

func (s *Server) listReconciliations(w http.ResponseWriter, r *http.Request) {
	items, err := s.reconciliations.List(r.Context(), r.URL.Query().Get("batch_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) reconcile(w http.ResponseWriter, r *http.Request) {
	var request api.ReconcileRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	summary, err := s.reconciliations.Reconcile(r.Context(), request.BatchID, request.InvoiceID, request.Actor)
	if err != nil {
		writeError(w, err)
		return
	}
	s.metrics.Reconciled()
	writeJSON(w, http.StatusOK, summary)
}
