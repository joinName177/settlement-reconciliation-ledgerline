package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/config"
	"example.com/settlement-reconciliation/internal/httpapi"
	"example.com/settlement-reconciliation/internal/metrics"
	"example.com/settlement-reconciliation/internal/service"
	"example.com/settlement-reconciliation/internal/store"
	"example.com/settlement-reconciliation/internal/worker"
)

func main() {
	cfg := config.Load()
	repo := store.NewMemoryStore()
	appClock := clock.RealClock{}
	partners := service.NewPartnerService(repo, appClock)
	settlements := service.NewSettlementService(repo, partners, appClock)
	invoices := service.NewInvoiceService(repo, partners, appClock)
	reconciliations := service.NewReconciliationService(repo, appClock, cfg.ToleranceCents)
	reports := service.NewReportService(repo)
	audits := service.NewAuditService(repo)
	appMetrics := metrics.New()
	if err := worker.SeedDemo(context.Background(), partners, settlements, invoices, appClock); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewServer(partners, settlements, invoices, reconciliations, reports, audits, appMetrics).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go worker.NewReconciliationWorker(cfg.ReconciliationTick, settlements).Run(ctx)
	go worker.NewExportWorker(45*time.Second, reports, "dashboard-export.json").Run(ctx)
	go func() {
		log.Printf("settlement service listening on %s environment=%s", cfg.HTTPAddr, cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server stopped: %v", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
