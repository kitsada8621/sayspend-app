package response

import (
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// User is a User as the API shows it: never the password hash.
type User struct {
	ID        string        `json:"id"`
	Email     string        `json:"email"`
	Role      entity.Role   `json:"role"`
	Status    entity.Status `json:"status"`
	CreatedAt time.Time     `json:"createdAt"`
}

// AuthToken is the data of a login or refresh.
type AuthToken struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"`
	User        User   `json:"user"`
}

// NewUser maps a User to its DTO.
func NewUser(u entity.User) User {
	return User{ID: u.ID, Email: u.Email, Role: u.Role, Status: u.Status, CreatedAt: u.CreatedAt.UTC()}
}

// CreatedUser is a new User with the Temporary Password that is shown this once.
type CreatedUser struct {
	User              User   `json:"user"`
	TemporaryPassword string `json:"temporaryPassword"`
}
