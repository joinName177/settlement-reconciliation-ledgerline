package api

import (
	"time"

	"example.com/settlement-reconciliation/internal/domain"
)

type CreatePartnerRequest struct {
	Name         string `json:"name"`
	ExternalCode string `json:"external_code"`
	Currency     string `json:"currency"`
	PaymentTerms int    `json:"payment_terms"`
	ContactEmail string `json:"contact_email"`
}

func (r CreatePartnerRequest) Partner() domain.Partner {
	return domain.Partner{
		Name:         r.Name,
		ExternalCode: r.ExternalCode,
		Currency:     r.Currency,
		PaymentTerms: r.PaymentTerms,
		ContactEmail: r.ContactEmail,
	}
}

type SettlementLineRequest struct {
	ShipmentID string `json:"shipment_id"`
	Amount     int64  `json:"amount"`
	FeeAmount  int64  `json:"fee_amount"`
	Currency   string `json:"currency"`
	Region     string `json:"region"`
}

func (r SettlementLineRequest) Line() domain.SettlementLine {
	return domain.SettlementLine{
		ShipmentID: r.ShipmentID,
		Amount:     r.Amount,
		FeeAmount:  r.FeeAmount,
		Currency:   r.Currency,
		Region:     r.Region,
	}
}

type CreateBatchRequest struct {
	PartnerID   string                  `json:"partner_id"`
	Currency    string                  `json:"currency"`
	PeriodStart time.Time               `json:"period_start"`
	PeriodEnd   time.Time               `json:"period_end"`
	LineItems   []SettlementLineRequest `json:"lines"`
}

func (r CreateBatchRequest) DomainLines() []domain.SettlementLine {
	lines := make([]domain.SettlementLine, 0, len(r.LineItems))
	for _, line := range r.LineItems {
		lines = append(lines, line.Line())
	}
	return lines
}

type CreateInvoiceRequest struct {
	PartnerID   string    `json:"partner_id"`
	Number      string    `json:"number"`
	Currency    string    `json:"currency"`
	TotalAmount int64     `json:"total_amount"`
	IssueDate   time.Time `json:"issue_date"`
	DueDate     time.Time `json:"due_date"`
}

func (r CreateInvoiceRequest) Invoice() domain.Invoice {
	return domain.Invoice{
		PartnerID:   r.PartnerID,
		Number:      r.Number,
		Currency:    r.Currency,
		TotalAmount: r.TotalAmount,
		IssueDate:   r.IssueDate,
		DueDate:     r.DueDate,
	}
}

type ReconcileRequest struct {
	BatchID   string `json:"batch_id"`
	InvoiceID string `json:"invoice_id"`
	Actor     string `json:"actor"`
}

type PaymentRequest struct {
	Amount int64 `json:"amount"`
}
