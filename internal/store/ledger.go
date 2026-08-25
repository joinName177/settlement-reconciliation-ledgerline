package store

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
)

func (s *MemoryStore) AddLedgerEntry(ctx context.Context, entry domain.LedgerEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if failure, exists := s.ledgerFailures[entry.ReferenceID]; exists {
		return failure
	}
	if _, exists := s.ledgerEntries[entry.ID]; exists {
		return ErrDuplicate
	}
	if !entry.IsBalanced() {
		return ErrLedgerRejected
	}
	s.ledgerEntries[entry.ID] = entry
	return nil
}

func (s *MemoryStore) ListLedgerEntries(ctx context.Context) ([]domain.LedgerEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.LedgerEntry, 0, len(s.ledgerEntries))
	for _, entry := range s.ledgerEntries {
		items = append(items, entry)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}
