package service

import (
	"context"
	"fmt"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/id"
	"example.com/settlement-reconciliation/internal/store"
	"example.com/settlement-reconciliation/internal/validation"
)

type InvoiceService struct {
	repo     store.Repository
	partners *PartnerService
	clock    clock.Clock
}

func NewInvoiceService(repo store.Repository, partners *PartnerService, c clock.Clock) *InvoiceService {
	return &InvoiceService{repo: repo, partners: partners, clock: c}
}

func (s *InvoiceService) Create(ctx context.Context, invoice domain.Invoice) (domain.Invoice, error) {
	if err := validation.Required(invoice.PartnerID, "partner_id"); err != nil {
		return domain.Invoice{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	if err := validation.PositiveAmount(invoice.TotalAmount, "total_amount"); err != nil {
		return domain.Invoice{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	if _, err := s.partners.Get(ctx, invoice.PartnerID); err != nil {
		return domain.Invoice{}, err
	}
	now := s.clock.Now()
	invoice.ID = id.New("invoice")
	invoice.Status = domain.InvoiceOpen
	invoice.IssueDate = defaultDate(invoice.IssueDate, now)
	invoice.DueDate = defaultDate(invoice.DueDate, now.AddDate(0, 0, 30))
	invoice.UpdatedAt = now
	if err := s.repo.SaveInvoice(ctx, invoice); err != nil {
		return domain.Invoice{}, err
	}
	return invoice, nil
}

func (s *InvoiceService) Get(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	return s.repo.GetInvoice(ctx, invoiceID)
}

func (s *InvoiceService) List(ctx context.Context) ([]domain.Invoice, error) {
	return s.repo.ListInvoices(ctx)
}

func (s *InvoiceService) RecordPayment(ctx context.Context, invoiceID string, amount int64) (domain.Invoice, error) {
	if err := validation.PositiveAmount(amount, "amount"); err != nil {
		return domain.Invoice{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	invoice, err := s.repo.GetInvoice(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	invoice.PaidAmount += amount
	if invoice.PaidAmount >= invoice.TotalAmount {
		invoice.PaidAmount = invoice.TotalAmount
		invoice.Status = domain.InvoicePaid
	}
	invoice.UpdatedAt = s.clock.Now()
	if err := s.repo.SaveInvoice(ctx, invoice); err != nil {
		return domain.Invoice{}, err
	}
	return invoice, nil
}

func defaultDate(value, fallback time.Time) time.Time {
	if value.IsZero() {
		return fallback
	}
	return value
}
