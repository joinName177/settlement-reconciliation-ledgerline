package service

import "errors"

var (
	ErrInvalidRequest       = errors.New("invalid request")
	ErrAlreadyReconciled    = errors.New("invoice already reconciled")
	ErrReconciliationReview = errors.New("reconciliation requires review")
	ErrPartnerUnavailable   = errors.New("partner cannot be settled")
)
