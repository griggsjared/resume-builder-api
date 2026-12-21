package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"uuid"
)

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleBasic UserRole = "basic"
)

func (r UserRole) Value() string {
	return string(r)
}

func (r UserRole) Label() string {
	if r == RoleAdmin {
		return "Admin"
	}

	return "Basic"
}

func (r UserRole) IsAdmin() bool {
	return r == RoleAdmin
}

type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	Role          UserRole  `json:"role" db:",default"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Subjects []Subject `json:"subjects,omitzero" model:"has_many"`
}

func (u User) AuthIdentifier() string {
	return u.ID.String()
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) IsAdmin() bool {
	return u.Role.IsAdmin()
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func UserSearch(term string) func(*model.Builder[User]) *model.Builder[User] {
	return func(q *model.Builder[User]) *model.Builder[User] {
		return q.WhereLike("email", "%"+term+"%", false)
	}
}

func ViewAnyUsers() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func ViewUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || user.ID == target.ID)
	}
}

func CreateUser() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func UpdateUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || user.ID == target.ID)
	}
}

func DeleteUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID != target.ID && user.IsAdmin())
	}
}

func ChangeUserRole() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}
