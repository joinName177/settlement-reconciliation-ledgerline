package service

import (
	"context"

	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/store"
)

type AuditService struct {
	repo store.Repository
}

func NewAuditService(repo store.Repository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) Events(ctx context.Context, entityID string) ([]domain.AuditEvent, error) {
	return s.repo.ListAuditEvents(ctx, entityID)
}
