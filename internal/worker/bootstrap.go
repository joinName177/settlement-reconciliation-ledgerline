package worker

import (
	"context"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/service"
)

func SeedDemo(ctx context.Context, partners *service.PartnerService, batches *service.SettlementService, invoices *service.InvoiceService, c clock.Clock) error {
	partner, err := partners.Register(ctx, domain.Partner{
		Name:         "Northwind Freight Cooperative",
		ExternalCode: "NW-FRT",
		Currency:     "USD",
		PaymentTerms: 30,
		ContactEmail: "settlements@northwind.example",
	})
	if err != nil {
		return err
	}
	start := c.Now().AddDate(0, -1, 0)
	end := c.Now()
	batch, err := batches.CreateBatch(ctx, partner.ID, "USD", start, end, []domain.SettlementLine{
		{ShipmentID: "SHP-10482", Amount: 128500, FeeAmount: 3200, Currency: "USD", Region: "west"},
		{ShipmentID: "SHP-10495", Amount: 94500, FeeAmount: 2100, Currency: "USD", Region: "central"},
		{ShipmentID: "SHP-10511", Amount: 76000, FeeAmount: 1800, Currency: "USD", Region: "east"},
	})
	if err != nil {
		return err
	}
	if _, err := batches.Submit(ctx, batch.ID); err != nil {
		return err
	}
	_, err = invoices.Create(ctx, domain.Invoice{
		PartnerID:   partner.ID,
		BatchID:     batch.ID,
		Number:      "INV-NW-2026-08",
		Currency:    "USD",
		TotalAmount: batch.NetAmount,
		IssueDate:   time.Time{},
	})
	return err
}
