package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/id"
	"example.com/settlement-reconciliation/internal/store"
	"example.com/settlement-reconciliation/internal/validation"
)

type SettlementService struct {
	repo     store.Repository
	partners *PartnerService
	clock    clock.Clock
}

func NewSettlementService(repo store.Repository, partners *PartnerService, c clock.Clock) *SettlementService {
	return &SettlementService{repo: repo, partners: partners, clock: c}
}

func (s *SettlementService) CreateBatch(ctx context.Context, partnerID, currency string, start, end time.Time, lines []domain.SettlementLine) (domain.SettlementBatch, error) {
	if err := validation.Required(partnerID, "partner_id"); err != nil {
		return domain.SettlementBatch{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	if err := validation.Currency(currency); err != nil {
		return domain.SettlementBatch{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	if !end.After(start) {
		return domain.SettlementBatch{}, fmt.Errorf("%w: period end must be after period start", ErrInvalidRequest)
	}
	partner, err := s.partners.Get(ctx, partnerID)
	if err != nil {
		return domain.SettlementBatch{}, err
	}
	if !partner.CanSettle() {
		return domain.SettlementBatch{}, ErrPartnerUnavailable
	}
	now := s.clock.Now()
	batch := domain.SettlementBatch{
		ID:          id.New("batch"),
		PartnerID:   partnerID,
		PeriodStart: start,
		PeriodEnd:   end,
		Currency:    strings.ToUpper(currency),
		Status:      domain.SettlementDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
		Lines:       normalizeLines(lines),
	}
	batch = batch.Recalculate()
	for _, line := range batch.Lines {
		if err := validation.PositiveAmount(line.Amount, "line.amount"); err != nil {
			return domain.SettlementBatch{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
		}
	}
	if err := s.repo.SaveBatch(ctx, batch); err != nil {
		return domain.SettlementBatch{}, err
	}
	return batch, nil
}

func (s *SettlementService) Get(ctx context.Context, batchID string) (domain.SettlementBatch, error) {
	return s.repo.GetBatch(ctx, batchID)
}

func (s *SettlementService) List(ctx context.Context) ([]domain.SettlementBatch, error) {
	return s.repo.ListBatches(ctx)
}

func (s *SettlementService) Submit(ctx context.Context, batchID string) (domain.SettlementBatch, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.SettlementBatch{}, err
	}
	if len(batch.Lines) == 0 {
		return domain.SettlementBatch{}, fmt.Errorf("%w: batch has no lines", ErrInvalidRequest)
	}
	if batch.IsFinal() {
		return batch, nil
	}
	batch.Status = domain.SettlementProcessing
	batch.UpdatedAt = s.clock.Now()
	if err := s.repo.SaveBatch(ctx, batch); err != nil {
		return domain.SettlementBatch{}, err
	}
	return batch, nil
}

func normalizeLines(lines []domain.SettlementLine) []domain.SettlementLine {
	normalized := make([]domain.SettlementLine, 0, len(lines))
	for _, line := range lines {
		line.ID = id.New("line")
		line.Status = "pending"
		normalized = append(normalized, line)
	}
	return normalized
}
