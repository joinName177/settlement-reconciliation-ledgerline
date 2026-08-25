package worker

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"example.com/settlement-reconciliation/internal/service"
)

type ExportWorker struct {
	interval time.Duration
	reports  *service.ReportService
	path     string
}

func NewExportWorker(interval time.Duration, reports *service.ReportService, path string) *ExportWorker {
	return &ExportWorker{interval: interval, reports: reports, path: path}
}

func (w *ExportWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.export(ctx)
		}
	}
}

func (w *ExportWorker) export(ctx context.Context) {
	report, err := w.reports.Dashboard(ctx)
	if err != nil {
		log.Printf("dashboard export failed: %v", err)
		return
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Printf("dashboard encode failed: %v", err)
		return
	}
	if err := os.WriteFile(w.path, data, 0o644); err != nil {
		log.Printf("dashboard export write failed: %v", err)
	}
}
