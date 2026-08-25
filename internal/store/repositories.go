package store

import (
	"context"

	"example.com/settlement-reconciliation/internal/domain"
)

type Repository interface {
	BatchRepository
	InvoiceRepository
	PartnerRepository
	ReconciliationRepository
	LedgerRepository
	AuditRepository
}

type BatchRepository interface {
	GetBatch(context.Context, string) (domain.SettlementBatch, error)
	SaveBatch(context.Context, domain.SettlementBatch) error
	ListBatches(context.Context) ([]domain.SettlementBatch, error)
}

type InvoiceRepository interface {
	GetInvoice(context.Context, string) (domain.Invoice, error)
	SaveInvoice(context.Context, domain.Invoice) error
	ListInvoices(context.Context) ([]domain.Invoice, error)
}

type PartnerRepository interface {
	GetPartner(context.Context, string) (domain.Partner, error)
	SavePartner(context.Context, domain.Partner) error
	ListPartners(context.Context) ([]domain.Partner, error)
}

type ReconciliationRepository interface {
	GetReconciliation(context.Context, string) (domain.ReconciliationItem, error)
	SaveReconciliation(context.Context, domain.ReconciliationItem) error
	ListReconciliations(context.Context, string) ([]domain.ReconciliationItem, error)
}

type LedgerRepository interface {
	AddLedgerEntry(context.Context, domain.LedgerEntry) error
	ListLedgerEntries(context.Context) ([]domain.LedgerEntry, error)
}

type AuditRepository interface {
	AddAuditEvent(context.Context, domain.AuditEvent) error
	ListAuditEvents(context.Context, string) ([]domain.AuditEvent, error)
}
