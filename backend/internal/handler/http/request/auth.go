// Package request reads and validates request bodies.
package request

import (
	"bytes"
	"encoding/json"
	"io"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
)

// Login is the body of POST /auth/login.
type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate returns one error per invalid field.
func (l Login) Validate() []domain.FieldError {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		fields = append(fields, domain.FieldError{Field: field, Rule: rule})
	}
	if rule := emailRule(l.Email); rule != "" {
		fail("email", rule)
	}
	switch {
	case l.Password == "":
		fail("password", "required")
	case utf8.RuneCountInString(l.Password) > auth.MaxPasswordLength:
		fail("password", "maxLength")
	}
	return fields
}

// emailRule names the rule an email breaks, or nothing.
func emailRule(value string) string {
	email := strings.TrimSpace(value)
	switch address, err := mail.ParseAddress(email); {
	case email == "":
		return "required"
	case utf8.RuneCountInString(email) > auth.MaxEmailLength:
		return "maxLength"
	case err != nil || address.Address != email:
		return "email"
	}
	return ""
}

// ChangePassword is the body of PUT /me/password.
type ChangePassword struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// Validate returns one error per invalid field.
func (p ChangePassword) Validate() []domain.FieldError {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		fields = append(fields, domain.FieldError{Field: field, Rule: rule})
	}
	switch {
	case p.CurrentPassword == "":
		fail("currentPassword", "required")
	case utf8.RuneCountInString(p.CurrentPassword) > auth.MaxPasswordLength:
		fail("currentPassword", "maxLength")
	}
	switch length := utf8.RuneCountInString(p.NewPassword); {
	case length == 0:
		fail("newPassword", "required")
	case length < auth.MinPasswordLength:
		fail("newPassword", "passwordMinLength")
	case length > auth.MaxPasswordLength:
		fail("newPassword", "maxLength")
	}
	return fields
}

// Bind decodes a JSON body into dest, rejecting unknown fields, and validates it.
// Requiring the JSON content type keeps plain HTML forms on other sites out.
func Bind(c fiber.Ctx, dest interface{ Validate() []domain.FieldError }) error {
	if !c.Is("json") {
		return &domain.Error{Code: domain.CodeBadRequest}
	}
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return &domain.Error{Code: domain.CodeBadRequest}
	}
	if _, err := decoder.Token(); err != io.EOF {
		return &domain.Error{Code: domain.CodeBadRequest}
	}
	if fields := dest.Validate(); len(fields) > 0 {
		return &domain.Error{Code: domain.CodeValidation, Fields: fields}
	}
	return nil
}
