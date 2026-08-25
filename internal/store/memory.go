package store

import (
	"errors"
	"sync"

	"example.com/settlement-reconciliation/internal/domain"
)

var (
	ErrNotFound       = errors.New("record not found")
	ErrDuplicate      = errors.New("duplicate record")
	ErrLedgerRejected = errors.New("ledger entry rejected")
)

type MemoryStore struct {
	mu              sync.RWMutex
	batches         map[string]domain.SettlementBatch
	invoices        map[string]domain.Invoice
	partners        map[string]domain.Partner
	reconciliations map[string]domain.ReconciliationItem
	ledgerEntries   map[string]domain.LedgerEntry
	audits          map[string]domain.AuditEvent
	ledgerFailures  map[string]error
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		batches:         make(map[string]domain.SettlementBatch),
		invoices:        make(map[string]domain.Invoice),
		partners:        make(map[string]domain.Partner),
		reconciliations: make(map[string]domain.ReconciliationItem),
		ledgerEntries:   make(map[string]domain.LedgerEntry),
		audits:          make(map[string]domain.AuditEvent),
		ledgerFailures:  make(map[string]error),
	}
}

func (s *MemoryStore) SetLedgerFailure(referenceID string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		delete(s.ledgerFailures, referenceID)
		return
	}
	s.ledgerFailures[referenceID] = err
}
