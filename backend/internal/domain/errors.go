// Package domain holds the business entities and rules.
package domain

import (
	"errors"
	"time"
)

// Code is a stable error code from the API catalog.
type Code string

const (
	CodeValidation   Code = "VALIDATION_ERROR"
	CodeBadRequest   Code = "BAD_REQUEST"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeTokenExpired Code = "TOKEN_EXPIRED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeNotFound     Code = "NOT_FOUND"
	CodeConflict     Code = "CONFLICT"
	CodeBusinessRule Code = "BUSINESS_RULE_VIOLATION"
	CodeRateLimited  Code = "RATE_LIMITED"
	CodeInternal     Code = "INTERNAL_ERROR"
)

// ErrActorNotAdmin reports that the Admin making a change stopped being an active Admin.
var ErrActorNotAdmin = errors.New("the actor is not an active admin")

// ErrNameTaken reports that the User already has an item of that name.
var ErrNameTaken = errors.New("the name is already taken")

// ErrUnknownCategory and ErrUnknownPaymentMethod report that the User has no such label.
var (
	ErrUnknownCategory      = errors.New("the user has no such category")
	ErrUnknownPaymentMethod = errors.New("the user has no such payment method")
)

// UnknownLabelError turns ErrUnknownCategory or ErrUnknownPaymentMethod into the business rule
// violation the API reports. It returns nil for any other error.
func UnknownLabelError(err error) error {
	switch {
	case errors.Is(err, ErrUnknownCategory):
		return &Error{Code: CodeBusinessRule, Reason: "unknown_category"}
	case errors.Is(err, ErrUnknownPaymentMethod):
		return &Error{Code: CodeBusinessRule, Reason: "unknown_payment_method"}
	}
	return nil
}

// Error is an expected failure.
type Error struct {
	Code   Code
	Fields []FieldError
	// Reason picks a message more precise than the one for Code.
	Reason string
	// RetryAfter tells a rate-limited client how long to wait.
	RetryAfter time.Duration
}

// FieldError names the rule an input field broke.
type FieldError struct {
	Field string
	Rule  string
}

func (e *Error) Error() string { return string(e.Code) }
