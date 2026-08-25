package domain

import "time"

type PartnerStatus string

const (
	PartnerActive    PartnerStatus = "active"
	PartnerSuspended PartnerStatus = "suspended"
)

type Partner struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	ExternalCode string        `json:"external_code"`
	Currency     string        `json:"currency"`
	PaymentTerms int           `json:"payment_terms"`
	Status       PartnerStatus `json:"status"`
	ContactEmail string        `json:"contact_email"`
	CreatedAt    time.Time     `json:"created_at"`
}

func (p Partner) CanSettle() bool {
	return p.Status == PartnerActive && p.Currency != "" && p.PaymentTerms >= 0
}
