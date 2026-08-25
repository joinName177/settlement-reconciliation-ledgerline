package ledger

import (
	"context"

	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/store"
)

type BalanceService struct {
	repo store.LedgerRepository
}

func NewBalanceService(repo store.LedgerRepository) *BalanceService {
	return &BalanceService{repo: repo}
}

func (s *BalanceService) Accounts(ctx context.Context) ([]domain.LedgerAccount, error) {
	entries, err := s.repo.ListLedgerEntries(ctx)
	if err != nil {
		return nil, err
	}
	accounts := make(map[string]domain.LedgerAccount)
	for _, entry := range entries {
		account := accounts[entry.Account]
		account.Name = entry.Account
		account.DebitTotal += entry.Debit
		account.CreditTotal += entry.Credit
		accounts[entry.Account] = account
	}
	result := make([]domain.LedgerAccount, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, account)
	}
	return result, nil
}
