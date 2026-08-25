package store

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
)

func (s *MemoryStore) GetReconciliation(ctx context.Context, itemID string) (domain.ReconciliationItem, error) {
	if err := ctx.Err(); err != nil {
		return domain.ReconciliationItem{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.reconciliations[itemID]
	if !ok {
		return domain.ReconciliationItem{}, ErrNotFound
	}
	return item, nil
}

func (s *MemoryStore) SaveReconciliation(ctx context.Context, item domain.ReconciliationItem) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconciliations[item.ID] = item
	return nil
}

func (s *MemoryStore) ListReconciliations(ctx context.Context, batchID string) ([]domain.ReconciliationItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.ReconciliationItem, 0)
	for _, item := range s.reconciliations {
		if batchID == "" || item.BatchID == batchID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}
