// Package entity holds the business entities.
package entity

import (
	"strings"
	"time"
)

// Role decides what a User may manage.
type Role string

// Status is the stage of a User's life cycle.
type Status string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"

	StatusInvited     Status = "invited"
	StatusActive      Status = "active"
	StatusDeactivated Status = "deactivated"
)

// MaxDisplayNameLength is how many characters a display name may have.
const MaxDisplayNameLength = 100

// User is a person with an account.
type User struct {
	ID    string
	Email string
	// DisplayName is empty when the User has set none.
	DisplayName  string
	PasswordHash string
	Role         Role
	Status       Status
	CreatedAt    time.Time
}

// RefreshToken is the stored form of a refresh token: only its hash is kept.
type RefreshToken struct {
	Hash      []byte
	UserID    string
	FamilyID  string
	ExpiresAt time.Time
}

// NormalizeEmail is the form an email is stored and looked up in.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// LinkPurpose is what a OneTimeLink lets its holder do.
type LinkPurpose string

const (
	PurposeInvitation    LinkPurpose = "invitation"
	PurposePasswordReset LinkPurpose = "passwordReset"
)

// RequiredStatus is the stage a User must be in for a link of this purpose to work.
func (p LinkPurpose) RequiredStatus() Status {
	if p == PurposeInvitation {
		return StatusInvited
	}
	return StatusActive
}

// OneTimeLink is the stored form of an Invitation or Reset Link: only the hash of its token is kept.
type OneTimeLink struct {
	Hash      []byte
	UserID    string
	Purpose   LinkPurpose
	ExpiresAt time.Time
	// UsedAt is zero until the link is used.
	UsedAt time.Time
}
