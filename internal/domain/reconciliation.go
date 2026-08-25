package domain

import "time"

type ReconciliationStatus string

const (
	ReconciliationMatched  ReconciliationStatus = "matched"
	ReconciliationReview   ReconciliationStatus = "review"
	ReconciliationRejected ReconciliationStatus = "rejected"
)

type ReconciliationItem struct {
	ID         string               `json:"id"`
	BatchID    string               `json:"batch_id"`
	InvoiceID  string               `json:"invoice_id"`
	Expected   int64                `json:"expected"`
	Actual     int64                `json:"actual"`
	Difference int64                `json:"difference"`
	Status     ReconciliationStatus `json:"status"`
	Reason     string               `json:"reason"`
	CreatedAt  time.Time            `json:"created_at"`
	ResolvedAt *time.Time           `json:"resolved_at,omitempty"`
}

func (r ReconciliationItem) WithinTolerance(tolerance int64) bool {
	difference := r.Difference
	if difference < 0 {
		difference = -difference
	}
	return difference <= tolerance
}

type ReconciliationSummary struct {
	BatchID       string `json:"batch_id"`
	InvoiceID     string `json:"invoice_id"`
	Expected      int64  `json:"expected"`
	Actual        int64  `json:"actual"`
	Difference    int64  `json:"difference"`
	Tolerance     int64  `json:"tolerance"`
	Status        string `json:"status"`
	LedgerEntryID string `json:"ledger_entry_id,omitempty"`
}
