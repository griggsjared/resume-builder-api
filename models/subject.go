package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"uuid"
)

type Subject struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *uuid.UUID `json:"user_id"`
	FirstName   string     `json:"first_name"`
	LastName    *string    `json:"last_name"`
	Title       *string    `json:"title"`
	City        *string    `json:"city"`
	State       *string    `json:"state"`
	PhoneNumber *string    `json:"phone_number"`
	Email       *string    `json:"email"`
	Overview    *string    `json:"overview"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User       *User              `json:"user,omitzero" model:"belongs_to"`
	Highlights []SubjectHighlight `json:"highlights,omitzero" model:"has_many"`
	Skills     []Skill            `json:"skills,omitzero" model:"has_many"`
	Employers  []Employer         `json:"employers,omitzero" model:"has_many"`
	Education  []Education        `json:"education,omitzero" model:"has_many"`
}

func (s Subject) FullName() string {
	if s.LastName == nil {
		return s.FirstName
	}

	return s.FirstName + " " + *s.LastName
}

func SubjectAuthorized(user *User) func(*model.Builder[Subject]) *model.Builder[Subject] {
	return func(q *model.Builder[Subject]) *model.Builder[Subject] {
		if user.IsAdmin() {
			return q
		}

		return q.WhereEq("user_id", user.ID)
	}
}

func SubjectSearch(term string) func(*model.Builder[Subject]) *model.Builder[Subject] {
	return func(q *model.Builder[Subject]) *model.Builder[Subject] {
		pattern := "%" + term + "%"

		return q.WhereGroup(func(q *model.Builder[Subject]) *model.Builder[Subject] {
			q = q.WhereLike("first_name", pattern, false).
				OrWhereLike("last_name", pattern, false).
				OrWhereLike("title", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone_number", pattern, false).
				OrWhereLike("city", pattern, false).
				OrWhereLike("state", pattern, false).
				OrWhereLike("overview", pattern, false)

			return q
		})
	}
}

func ViewAnySubjects() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func ViewSubject(subject *Subject) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || subject.UserID != nil && *subject.UserID == user.ID)
	}
}

func CreateSubject() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func UpdateSubject(subject *Subject) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || subject.UserID != nil && *subject.UserID == user.ID)
	}
}

func DeleteSubject(subject *Subject) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || subject.UserID != nil && *subject.UserID == user.ID)
	}
}

func AssignSubjectUser() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}
