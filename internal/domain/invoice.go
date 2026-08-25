package domain

import "time"

type InvoiceStatus string

const (
	InvoiceOpen     InvoiceStatus = "open"
	InvoiceMatched  InvoiceStatus = "matched"
	InvoiceDisputed InvoiceStatus = "disputed"
	InvoicePaid     InvoiceStatus = "paid"
)

type Invoice struct {
	ID          string        `json:"id"`
	PartnerID   string        `json:"partner_id"`
	BatchID     string        `json:"batch_id"`
	Number      string        `json:"number"`
	Currency    string        `json:"currency"`
	TotalAmount int64         `json:"total_amount"`
	PaidAmount  int64         `json:"paid_amount"`
	Status      InvoiceStatus `json:"status"`
	IssueDate   time.Time     `json:"issue_date"`
	DueDate     time.Time     `json:"due_date"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

func (i Invoice) Outstanding() int64 {
	remaining := i.TotalAmount - i.PaidAmount
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (i Invoice) IsSettled() bool {
	return i.Status == InvoiceMatched || i.Status == InvoicePaid
}
