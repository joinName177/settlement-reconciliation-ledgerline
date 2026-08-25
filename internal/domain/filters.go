package domain

import (
	"sort"
	"strings"
	"time"
)

type BatchFilter struct {
	PartnerID string
	Status    SettlementStatus
	From      time.Time
	To        time.Time
	Search    string
}

func (f BatchFilter) Match(batch SettlementBatch) bool {
	if f.PartnerID != "" && batch.PartnerID != f.PartnerID {
		return false
	}
	if f.Status != "" && batch.Status != f.Status {
		return false
	}
	if !f.From.IsZero() && batch.PeriodEnd.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && batch.PeriodStart.After(f.To) {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(batch.ID), strings.ToLower(f.Search)) {
		return false
	}
	return true
}

func FilterBatches(batches []SettlementBatch, filter BatchFilter) []SettlementBatch {
	result := make([]SettlementBatch, 0, len(batches))
	for _, batch := range batches {
		if filter.Match(batch) {
			result = append(result, batch)
		}
	}
	return result
}

func SortBatchesByAmount(batches []SettlementBatch, descending bool) {
	sort.SliceStable(batches, func(i, j int) bool {
		if descending {
			return batches[i].NetAmount > batches[j].NetAmount
		}
		return batches[i].NetAmount < batches[j].NetAmount
	})
}

type InvoiceFilter struct {
	PartnerID string
	Status    InvoiceStatus
	DueBefore *time.Time
	Search    string
}

func (f InvoiceFilter) Match(invoice Invoice) bool {
	if f.PartnerID != "" && invoice.PartnerID != f.PartnerID {
		return false
	}
	if f.Status != "" && invoice.Status != f.Status {
		return false
	}
	if f.DueBefore != nil && invoice.DueDate.After(*f.DueBefore) {
		return false
	}
	needle := strings.ToLower(strings.TrimSpace(f.Search))
	if needle != "" && !strings.Contains(strings.ToLower(invoice.Number), needle) {
		return false
	}
	return true
}

func FilterInvoices(invoices []Invoice, filter InvoiceFilter) []Invoice {
	result := make([]Invoice, 0, len(invoices))
	for _, invoice := range invoices {
		if filter.Match(invoice) {
			result = append(result, invoice)
		}
	}
	return result
}

type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

type SettlementRisk struct {
	BatchID       string    `json:"batch_id"`
	PartnerID     string    `json:"partner_id"`
	Amount        int64     `json:"amount"`
	OpenDays      int       `json:"open_days"`
	Risk          RiskLevel `json:"risk"`
	Signals       []string  `json:"signals"`
	RecommendedBy time.Time `json:"recommended_by"`
}

func AssessSettlementRisk(batch SettlementBatch, now time.Time) SettlementRisk {
	openDays := int(now.Sub(batch.UpdatedAt).Hours() / 24)
	if openDays < 0 {
		openDays = 0
	}
	risk := RiskLow
	signals := make([]string, 0, 3)
	if batch.NetAmount >= 500000 {
		risk = RiskMedium
		signals = append(signals, "high-value-batch")
	}
	if openDays >= 7 {
		risk = RiskMedium
		signals = append(signals, "aging-batch")
	}
	if batch.Status == SettlementFailed {
		risk = RiskHigh
		signals = append(signals, "previous-processing-failure")
	}
	if batch.Status == SettlementDraft && openDays >= 14 {
		risk = RiskHigh
		signals = append(signals, "stale-draft")
	}
	recommendedBy := batch.PeriodEnd.AddDate(0, 0, 3)
	return SettlementRisk{
		BatchID:       batch.ID,
		PartnerID:     batch.PartnerID,
		Amount:        batch.NetAmount,
		OpenDays:      openDays,
		Risk:          risk,
		Signals:       signals,
		RecommendedBy: recommendedBy,
	}
}
