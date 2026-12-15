package request

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// Paging is the page of a list a request asks for.
type Paging struct {
	Page     int
	PageSize int
}

// UserList is the query of GET /admin/users.
type UserList struct {
	Paging
	Status entity.Status
}

// ParsePage reads and validates the query of a list.
func ParsePage(c fiber.Ctx) (Paging, error) {
	page, fields := readPage(c)
	if len(fields) > 0 {
		return Paging{}, &domain.Error{Code: domain.CodeValidation, Fields: fields}
	}
	return page, nil
}

// ParseUserList reads and validates the query of GET /admin/users.
func ParseUserList(c fiber.Ctx) (UserList, error) {
	page, fields := readPage(c)
	query := UserList{Paging: page, Status: entity.Status(c.Query("status"))}
	switch query.Status {
	case "", entity.StatusInvited, entity.StatusActive, entity.StatusDeactivated:
	default:
		fields = append(fields, domain.FieldError{Field: "status", Rule: "invalidValue"})
	}
	if len(fields) > 0 {
		return UserList{}, &domain.Error{Code: domain.CodeValidation, Fields: fields}
	}
	return query, nil
}

func readPage(c fiber.Ctx) (Paging, []domain.FieldError) {
	var fields []domain.FieldError
	number := func(name string, fallback, highest int) int {
		raw := c.Query(name)
		if raw == "" {
			return fallback
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > highest {
			fields = append(fields, domain.FieldError{Field: name, Rule: "invalidValue"})
		}
		return value
	}
	page := Paging{
		// The bound keeps the offset from overflowing.
		Page:     number("page", 1, math.MaxInt32),
		PageSize: number("pageSize", defaultPageSize, maxPageSize),
	}
	return page, fields
}

var uuidShape = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ID reads the id of the path, in the lower case the database returns, so that two ids can
// be compared. Anything else names no resource.
func ID(c fiber.Ctx) (string, error) {
	id := strings.ToLower(c.Params("id"))
	if !uuidShape.MatchString(id) {
		return "", &domain.Error{Code: domain.CodeNotFound}
	}
	return id, nil
}

// CreateUser is the body of POST /admin/users.
type CreateUser struct {
	Email string `json:"email"`
}

// Validate returns one error per invalid field.
func (u CreateUser) Validate() []domain.FieldError {
	if rule := emailRule(u.Email); rule != "" {
		return []domain.FieldError{{Field: "email", Rule: rule}}
	}
	return nil
}

// UserStatus is the body of PUT /admin/users/{id}/status.
type UserStatus struct {
	Status entity.Status `json:"status"`
}

// Validate returns one error per invalid field.
func (u UserStatus) Validate() []domain.FieldError {
	switch u.Status {
	case entity.StatusActive, entity.StatusDeactivated:
		return nil
	case "":
		return []domain.FieldError{{Field: "status", Rule: "required"}}
	default:
		return []domain.FieldError{{Field: "status", Rule: "invalidValue"}}
	}
}

// The methods of a password reset.
const (
	ResetByTemporaryPassword = "temporaryPassword"
	ResetByLink              = "link"
)

// PasswordReset is the body of POST /admin/users/{id}/password-reset.
type PasswordReset struct {
	Method string `json:"method"`
}

// Validate returns one error per invalid field.
func (r PasswordReset) Validate() []domain.FieldError {
	switch r.Method {
	case ResetByTemporaryPassword, ResetByLink:
		return nil
	case "":
		return []domain.FieldError{{Field: "method", Rule: "required"}}
	default:
		return []domain.FieldError{{Field: "method", Rule: "invalidValue"}}
	}
}
