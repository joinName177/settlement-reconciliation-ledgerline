package service

import (
	"context"
	"fmt"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/id"
	"example.com/settlement-reconciliation/internal/store"
)

type ReconciliationService struct {
	repo      store.Repository
	clock     clock.Clock
	tolerance int64
}

func NewReconciliationService(repo store.Repository, c clock.Clock, tolerance int64) *ReconciliationService {
	return &ReconciliationService{repo: repo, clock: c, tolerance: tolerance}
}

func (s *ReconciliationService) Reconcile(ctx context.Context, batchID, invoiceID, actor string) (domain.ReconciliationSummary, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.ReconciliationSummary{}, err
	}
	invoice, err := s.repo.GetInvoice(ctx, invoiceID)
	if err != nil {
		return domain.ReconciliationSummary{}, err
	}
	if invoice.BatchID != "" && invoice.BatchID != batch.ID {
		return domain.ReconciliationSummary{}, fmt.Errorf("%w: invoice belongs to another batch", ErrInvalidRequest)
	}
	if invoice.IsSettled() {
		return domain.ReconciliationSummary{}, ErrAlreadyReconciled
	}
	expected := batch.NetAmount
	actual := invoice.Outstanding()
	previousStatus := invoice.Status
	previousBatchID := invoice.BatchID
	item := domain.ReconciliationItem{
		ID:         id.New("recon"),
		BatchID:    batch.ID,
		InvoiceID:  invoice.ID,
		Expected:   expected,
		Actual:     actual,
		Difference: actual - expected,
		CreatedAt:  s.clock.Now(),
	}
	summary := domain.ReconciliationSummary{
		BatchID:    batch.ID,
		InvoiceID:  invoice.ID,
		Expected:   expected,
		Actual:     actual,
		Difference: item.Difference,
		Tolerance:  s.tolerance,
	}
	if !item.WithinTolerance(s.tolerance) {
		item.Status = domain.ReconciliationReview
		item.Reason = "amount outside configured tolerance"
		summary.Status = string(item.Status)
		if saveErr := s.repo.SaveReconciliation(ctx, item); saveErr != nil {
			return domain.ReconciliationSummary{}, saveErr
		}
		return summary, ErrReconciliationReview
	}

	invoice.Status = domain.InvoiceMatched
	invoice.BatchID = batch.ID
	invoice.UpdatedAt = s.clock.Now()
	if err := s.repo.SaveInvoice(ctx, invoice); err != nil {
		return domain.ReconciliationSummary{}, err
	}
	entry := domain.LedgerEntry{
		ID:          id.New("ledger"),
		ReferenceID: batch.ID,
		Account:     "accounts-payable",
		Currency:    batch.Currency,
		Debit:       expected,
		Credit:      0,
		Description: "settlement reconciliation " + batch.ID,
		CreatedAt:   s.clock.Now(),
	}
	if err := s.repo.AddLedgerEntry(ctx, entry); err != nil {
		invoice.Status = previousStatus
		invoice.BatchID = previousBatchID
		invoice.UpdatedAt = s.clock.Now()
		_ = s.repo.SaveInvoice(ctx, invoice)
		return domain.ReconciliationSummary{}, fmt.Errorf("post reconciliation ledger: %w", err)
	}
	item.Status = domain.ReconciliationMatched
	summary.Status = string(item.Status)
	summary.LedgerEntryID = entry.ID
	if err := s.repo.SaveReconciliation(ctx, item); err != nil {
		return domain.ReconciliationSummary{}, err
	}
	batch.Status = domain.SettlementReconciled
	batch.UpdatedAt = s.clock.Now()
	if err := s.repo.SaveBatch(ctx, batch); err != nil {
		return domain.ReconciliationSummary{}, err
	}
	_ = s.repo.AddAuditEvent(ctx, domain.AuditEvent{
		ID:         id.New("audit"),
		EntityType: "reconciliation",
		EntityID:   item.ID,
		Action:     "matched",
		Actor:      actor,
		Details:    "invoice matched to settlement batch",
		CreatedAt:  s.clock.Now(),
	})
	return summary, nil
}

func (s *ReconciliationService) List(ctx context.Context, batchID string) ([]domain.ReconciliationItem, error) {
	return s.repo.ListReconciliations(ctx, batchID)
}
