package worker

import (
	"context"
	"log"
	"time"

	"example.com/settlement-reconciliation/internal/service"
)

type ReconciliationWorker struct {
	interval time.Duration
	batches  *service.SettlementService
}

func NewReconciliationWorker(interval time.Duration, batches *service.SettlementService) *ReconciliationWorker {
	return &ReconciliationWorker{interval: interval, batches: batches}
}

func (w *ReconciliationWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *ReconciliationWorker) process(ctx context.Context) {
	batches, err := w.batches.List(ctx)
	if err != nil {
		log.Printf("reconciliation worker list failed: %v", err)
		return
	}
	for _, batch := range batches {
		if batch.Status != "draft" {
			continue
		}
		if _, err := w.batches.Submit(ctx, batch.ID); err != nil {
			log.Printf("reconciliation worker submit failed batch=%s err=%v", batch.ID, err)
		}
	}
}
