package service

import (
	"context"
	"fmt"
	"strings"

	"example.com/settlement-reconciliation/internal/clock"
	"example.com/settlement-reconciliation/internal/domain"
	"example.com/settlement-reconciliation/internal/id"
	"example.com/settlement-reconciliation/internal/store"
	"example.com/settlement-reconciliation/internal/validation"
)

type PartnerService struct {
	repo  store.Repository
	clock clock.Clock
}

func NewPartnerService(repo store.Repository, c clock.Clock) *PartnerService {
	return &PartnerService{repo: repo, clock: c}
}

func (s *PartnerService) Register(ctx context.Context, partner domain.Partner) (domain.Partner, error) {
	if err := validation.Required(partner.Name, "name"); err != nil {
		return domain.Partner{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	if err := validation.Currency(partner.Currency); err != nil {
		return domain.Partner{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	partner.ID = id.New("partner")
	partner.Name = strings.TrimSpace(partner.Name)
	partner.ExternalCode = strings.TrimSpace(partner.ExternalCode)
	partner.Currency = strings.ToUpper(partner.Currency)
	partner.Status = domain.PartnerActive
	partner.CreatedAt = s.clock.Now()
	if err := s.repo.SavePartner(ctx, partner); err != nil {
		return domain.Partner{}, err
	}
	return partner, nil
}

func (s *PartnerService) Get(ctx context.Context, partnerID string) (domain.Partner, error) {
	return s.repo.GetPartner(ctx, partnerID)
}

func (s *PartnerService) List(ctx context.Context) ([]domain.Partner, error) {
	return s.repo.ListPartners(ctx)
}

func (s *PartnerService) Suspend(ctx context.Context, partnerID string) (domain.Partner, error) {
	partner, err := s.repo.GetPartner(ctx, partnerID)
	if err != nil {
		return domain.Partner{}, err
	}
	partner.Status = domain.PartnerSuspended
	if err := s.repo.SavePartner(ctx, partner); err != nil {
		return domain.Partner{}, err
	}
	return partner, nil
}
