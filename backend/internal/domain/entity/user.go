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

// User is a person with an account.
type User struct {
	ID           string
	Email        string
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
