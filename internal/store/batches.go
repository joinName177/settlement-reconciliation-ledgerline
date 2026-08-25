package store

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
)

func (s *MemoryStore) GetBatch(ctx context.Context, batchID string) (domain.SettlementBatch, error) {
	if err := ctx.Err(); err != nil {
		return domain.SettlementBatch{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	batch, ok := s.batches[batchID]
	if !ok {
		return domain.SettlementBatch{}, ErrNotFound
	}
	batch.Lines = append([]domain.SettlementLine(nil), batch.Lines...)
	return batch, nil
}

func (s *MemoryStore) SaveBatch(ctx context.Context, batch domain.SettlementBatch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	batch.Lines = append([]domain.SettlementLine(nil), batch.Lines...)
	s.batches[batch.ID] = batch
	return nil
}

func (s *MemoryStore) ListBatches(ctx context.Context) ([]domain.SettlementBatch, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.SettlementBatch, 0, len(s.batches))
	for _, batch := range s.batches {
		batch.Lines = append([]domain.SettlementLine(nil), batch.Lines...)
		items = append(items, batch)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return items, nil
}
