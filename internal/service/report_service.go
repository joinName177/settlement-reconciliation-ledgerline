package service

import (
	"context"
	"sort"

	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/store"
)

type ReportService struct {
	repo store.Repository
}

type DashboardReport struct {
	OpenBatches       int64                    `json:"open_batches"`
	ProcessingBatches int64                    `json:"processing_batches"`
	ReviewItems       int64                    `json:"review_items"`
	MatchedAmount     int64                    `json:"matched_amount"`
	OutstandingAmount int64                    `json:"outstanding_amount"`
	Partners          []PartnerExposure        `json:"partners"`
	RecentBatches     []domain.SettlementBatch `json:"recent_batches"`
}

type PartnerExposure struct {
	PartnerID string `json:"partner_id"`
	Name      string `json:"name"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

func NewReportService(repo store.Repository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) Dashboard(ctx context.Context) (DashboardReport, error) {
	batches, err := s.repo.ListBatches(ctx)
	if err != nil {
		return DashboardReport{}, err
	}
	invoices, err := s.repo.ListInvoices(ctx)
	if err != nil {
		return DashboardReport{}, err
	}
	items, err := s.repo.ListReconciliations(ctx, "")
	if err != nil {
		return DashboardReport{}, err
	}
	partners, err := s.repo.ListPartners(ctx)
	if err != nil {
		return DashboardReport{}, err
	}
	report := DashboardReport{
		RecentBatches: batches,
		Partners:      make([]PartnerExposure, 0, len(partners)),
	}
	for _, batch := range batches {
		switch batch.Status {
		case domain.SettlementDraft:
			report.OpenBatches++
		case domain.SettlementProcessing:
			report.ProcessingBatches++
		}
		if batch.Status == domain.SettlementReconciled || batch.Status == domain.SettlementPaid {
			report.MatchedAmount += batch.NetAmount
		}
	}
	for _, invoice := range invoices {
		report.OutstandingAmount += invoice.Outstanding()
	}
	for _, item := range items {
		if item.Status == domain.ReconciliationReview {
			report.ReviewItems++
		}
	}
	sort.Slice(report.RecentBatches, func(i, j int) bool {
		return report.RecentBatches[i].UpdatedAt.After(report.RecentBatches[j].UpdatedAt)
	})
	for _, partner := range partners {
		exposure := PartnerExposure{
			PartnerID: partner.ID,
			Name:      partner.Name,
			Currency:  partner.Currency,
		}
		for _, invoice := range invoices {
			if invoice.PartnerID == partner.ID {
				exposure.Amount += invoice.Outstanding()
			}
		}
		report.Partners = append(report.Partners, exposure)
	}
	return report, nil
}
