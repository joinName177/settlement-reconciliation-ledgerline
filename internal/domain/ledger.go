package domain

import "time"

type LedgerEntry struct {
	ID          string    `json:"id"`
	ReferenceID string    `json:"reference_id"`
	Account     string    `json:"account"`
	Currency    string    `json:"currency"`
	Debit       int64     `json:"debit"`
	Credit      int64     `json:"credit"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (e LedgerEntry) Balance() int64 {
	return e.Debit - e.Credit
}

func (e LedgerEntry) IsBalanced() bool {
	return e.Debit >= 0 && e.Credit >= 0 && (e.Debit > 0 || e.Credit > 0)
}

type LedgerAccount struct {
	Name        string `json:"name"`
	Currency    string `json:"currency"`
	DebitTotal  int64  `json:"debit_total"`
	CreditTotal int64  `json:"credit_total"`
}

func (a LedgerAccount) Net() int64 {
	return a.DebitTotal - a.CreditTotal
}
