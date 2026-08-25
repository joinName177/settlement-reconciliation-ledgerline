package domain

import "time"

type SettlementStatus string

const (
	SettlementDraft      SettlementStatus = "draft"
	SettlementProcessing SettlementStatus = "processing"
	SettlementReconciled SettlementStatus = "reconciled"
	SettlementFailed     SettlementStatus = "failed"
	SettlementPaid       SettlementStatus = "paid"
)

type SettlementBatch struct {
	ID          string           `json:"id"`
	PartnerID   string           `json:"partner_id"`
	PeriodStart time.Time        `json:"period_start"`
	PeriodEnd   time.Time        `json:"period_end"`
	Currency    string           `json:"currency"`
	GrossAmount int64            `json:"gross_amount"`
	FeeAmount   int64            `json:"fee_amount"`
	NetAmount   int64            `json:"net_amount"`
	Status      SettlementStatus `json:"status"`
	LineCount   int              `json:"line_count"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	Lines       []SettlementLine `json:"lines,omitempty"`
}

type SettlementLine struct {
	ID         string `json:"id"`
	BatchID    string `json:"batch_id"`
	ShipmentID string `json:"shipment_id"`
	Amount     int64  `json:"amount"`
	FeeAmount  int64  `json:"fee_amount"`
	Currency   string `json:"currency"`
	Region     string `json:"region"`
	Status     string `json:"status"`
}

func (b SettlementBatch) Recalculate() SettlementBatch {
	b.GrossAmount = 0
	b.FeeAmount = 0
	for _, line := range b.Lines {
		b.GrossAmount += line.Amount
		b.FeeAmount += line.FeeAmount
	}
	b.NetAmount = b.GrossAmount - b.FeeAmount
	b.LineCount = len(b.Lines)
	return b
}

func (b SettlementBatch) IsFinal() bool {
	return b.Status == SettlementReconciled || b.Status == SettlementPaid
}
