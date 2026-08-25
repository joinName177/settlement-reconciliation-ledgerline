package httpapi

import (
	"net/http"

	"example.com/settlement-reconciliation/internal/api"
)

func (s *Server) listPartners(w http.ResponseWriter, r *http.Request) {
	items, err := s.partners.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createPartner(w http.ResponseWriter, r *http.Request) {
	var request api.CreatePartnerRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	partner, err := s.partners.Register(r.Context(), request.Partner())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, partner)
}
