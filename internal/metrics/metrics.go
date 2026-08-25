package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	requests   atomic.Int64
	successes  atomic.Int64
	failures   atomic.Int64
	reconciled atomic.Int64
}

func New() *Metrics {
	return &Metrics{}
}

func (m *Metrics) Request(success bool) {
	m.requests.Add(1)
	if success {
		m.successes.Add(1)
		return
	}
	m.failures.Add(1)
}

func (m *Metrics) Reconciled() {
	m.reconciled.Add(1)
}

func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "settlement_requests_total %d\n", m.requests.Load())
	_, _ = fmt.Fprintf(w, "settlement_requests_success_total %d\n", m.successes.Load())
	_, _ = fmt.Fprintf(w, "settlement_requests_failure_total %d\n", m.failures.Load())
	_, _ = fmt.Fprintf(w, "settlement_reconciled_total %d\n", m.reconciled.Load())
}
