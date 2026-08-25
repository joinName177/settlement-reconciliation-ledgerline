package service

import (
	"context"
	"sort"
	"time"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/store"
)

type RiskService struct {
	repo  store.Repository
	clock clock.Clock
}

func NewRiskService(repo store.Repository, c clock.Clock) *RiskService {
	return &RiskService{repo: repo, clock: c}
}

func (s *RiskService) OpenBatchRisks(ctx context.Context) ([]domain.SettlementRisk, error) {
	batches, err := s.repo.ListBatches(ctx)
	if err != nil {
		return nil, err
	}
	risks := make([]domain.SettlementRisk, 0, len(batches))
	for _, batch := range batches {
		if batch.IsFinal() {
			continue
		}
		risks = append(risks, domain.AssessSettlementRisk(batch, s.clock.Now()))
	}
	sort.SliceStable(risks, func(i, j int) bool {
		if risks[i].Risk != risks[j].Risk {
			return riskWeight(risks[i].Risk) > riskWeight(risks[j].Risk)
		}
		return risks[i].Amount > risks[j].Amount
	})
	return risks, nil
}

func (s *RiskService) DueForEscalation(ctx context.Context) ([]domain.SettlementRisk, error) {
	risks, err := s.OpenBatchRisks(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.SettlementRisk, 0, len(risks))
	for _, risk := range risks {
		if !risk.RecommendedBy.After(s.clock.Now().Add(24*time.Hour)) || risk.Risk == domain.RiskHigh {
			result = append(result, risk)
		}
	}
	return result, nil
}

func riskWeight(risk domain.RiskLevel) int {
	switch risk {
	case domain.RiskHigh:
		return 3
	case domain.RiskMedium:
		return 2
	default:
		return 1
	}
}
