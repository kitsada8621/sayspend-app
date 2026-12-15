package response

import (
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// User is a User as the API shows it: never the password hash.
type User struct {
	ID          string        `json:"id"`
	Email       string        `json:"email"`
	Role        entity.Role   `json:"role"`
	Status      entity.Status `json:"status"`
	DisplayName string        `json:"displayName,omitempty"`
	CreatedAt   time.Time     `json:"createdAt"`
}

// AuthToken is the data of a login or refresh.
type AuthToken struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"`
	User        User   `json:"user"`
}

// NewUser maps a User to its DTO.
func NewUser(u entity.User) User {
	return User{ID: u.ID, Email: u.Email, Role: u.Role, Status: u.Status, DisplayName: u.DisplayName, CreatedAt: u.CreatedAt.UTC()}
}

// CreatedUser is a new User with the Temporary Password that is shown this once.
type CreatedUser struct {
	User              User   `json:"user"`
	TemporaryPassword string `json:"temporaryPassword"`
}

// LinkResult is a new Invitation or Reset Link, which is shown this once.
type LinkResult struct {
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expiresAt"`
	EmailSent bool      `json:"emailSent"`
}

// LinkInfo is what the set-password page learns about a usable link.
type LinkInfo struct {
	Purpose   entity.LinkPurpose `json:"purpose"`
	Email     string             `json:"email"`
	ExpiresAt time.Time          `json:"expiresAt"`
}

// TemporaryPassword is the outcome of a password reset by Temporary Password.
type TemporaryPassword struct {
	Method            string `json:"method"`
	TemporaryPassword string `json:"temporaryPassword"`
}

// ResetLink is the outcome of a password reset by link.
type ResetLink struct {
	Method string `json:"method"`
	LinkResult
}
