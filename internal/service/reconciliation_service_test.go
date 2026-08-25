package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/store"
)

func TestReconcile_RetryAfterLedgerFailure(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	repo := store.NewMemoryStore()
	appClock := clock.FixedClock{Value: now}
	partners := NewPartnerService(repo, appClock)
	settlements := NewSettlementService(repo, partners, appClock)
	invoices := NewInvoiceService(repo, partners, appClock)
	reconciliations := NewReconciliationService(repo, appClock, 100)

	partner, err := partners.Register(ctx, domain.Partner{
		Name:         "Retry Logistics",
		Currency:     "USD",
		PaymentTerms: 30,
	})
	if err != nil {
		t.Fatalf("register partner: %v", err)
	}
	batch, err := settlements.CreateBatch(ctx, partner.ID, "USD", now.AddDate(0, -1, 0), now, []domain.SettlementLine{
		{ShipmentID: "SHP-RETRY-01", Amount: 10000, Currency: "USD"},
	})
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	invoice, err := invoices.Create(ctx, domain.Invoice{
		PartnerID:   partner.ID,
		Number:      "INV-RETRY-01",
		Currency:    "USD",
		TotalAmount: batch.NetAmount,
	})
	if err != nil {
		t.Fatalf("create invoice: %v", err)
	}

	repo.SetLedgerFailure(batch.ID, errors.New("temporary ledger outage"))
	if _, err := reconciliations.Reconcile(ctx, batch.ID, invoice.ID, "retry-test"); err == nil {
		t.Fatal("expected the first reconciliation attempt to fail")
	}
	afterFailure, err := invoices.Get(ctx, invoice.ID)
	if err != nil {
		t.Fatalf("load invoice after failed reconciliation: %v", err)
	}
	if afterFailure.Status != domain.InvoiceOpen {
		t.Fatalf("invoice status after failed ledger write = %q, want %q", afterFailure.Status, domain.InvoiceOpen)
	}
	if entries, err := repo.ListLedgerEntries(ctx); err != nil {
		t.Fatalf("list ledger entries after failure: %v", err)
	} else if len(entries) != 0 {
		t.Fatalf("ledger entries after failed write = %d, want 0", len(entries))
	}

	repo.SetLedgerFailure(batch.ID, nil)
	if _, err := reconciliations.Reconcile(ctx, batch.ID, invoice.ID, "retry-test"); err != nil {
		t.Fatalf("retry reconciliation: %v", err)
	}
	afterRetry, err := invoices.Get(ctx, invoice.ID)
	if err != nil {
		t.Fatalf("load invoice after retry: %v", err)
	}
	if afterRetry.Status != domain.InvoiceMatched {
		t.Fatalf("invoice status after retry = %q, want %q", afterRetry.Status, domain.InvoiceMatched)
	}
	entries, err := repo.ListLedgerEntries(ctx)
	if err != nil {
		t.Fatalf("list ledger entries after retry: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("ledger entries after retry = %d, want 1", len(entries))
	}
}
