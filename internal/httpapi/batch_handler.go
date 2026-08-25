package httpapi

import (
	"net/http"

	"example.com/settlement-reconciliation/internal/api"
)

func (s *Server) listBatches(w http.ResponseWriter, r *http.Request) {
	items, err := s.settlements.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	var request api.CreateBatchRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	batch, err := s.settlements.CreateBatch(r.Context(), request.PartnerID, request.Currency, request.PeriodStart, request.PeriodEnd, request.DomainLines())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) submitBatch(w http.ResponseWriter, r *http.Request) {
	batch, err := s.settlements.Submit(r.Context(), pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, batch)
}
