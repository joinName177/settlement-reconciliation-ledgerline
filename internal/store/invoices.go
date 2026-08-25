package store

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
)

func (s *MemoryStore) GetInvoice(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	if err := ctx.Err(); err != nil {
		return domain.Invoice{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invoice, ok := s.invoices[invoiceID]
	if !ok {
		return domain.Invoice{}, ErrNotFound
	}
	return invoice, nil
}

func (s *MemoryStore) SaveInvoice(ctx context.Context, invoice domain.Invoice) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invoices[invoice.ID] = invoice
	return nil
}

func (s *MemoryStore) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Invoice, 0, len(s.invoices))
	for _, invoice := range s.invoices {
		items = append(items, invoice)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return items, nil
}
