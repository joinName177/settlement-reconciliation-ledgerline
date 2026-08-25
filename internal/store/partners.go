package store

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
)

func (s *MemoryStore) GetPartner(ctx context.Context, partnerID string) (domain.Partner, error) {
	if err := ctx.Err(); err != nil {
		return domain.Partner{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	partner, ok := s.partners[partnerID]
	if !ok {
		return domain.Partner{}, ErrNotFound
	}
	return partner, nil
}

func (s *MemoryStore) SavePartner(ctx context.Context, partner domain.Partner) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.partners[partner.ID] = partner
	return nil
}

func (s *MemoryStore) ListPartners(ctx context.Context) ([]domain.Partner, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Partner, 0, len(s.partners))
	for _, partner := range s.partners {
		items = append(items, partner)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, nil
}
