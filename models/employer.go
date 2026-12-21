package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"uuid"
)

type Employer struct {
	ID        uuid.UUID  `json:"id"`
	SubjectID *uuid.UUID `json:"subject_id"`
	Name      string     `json:"name"`
	City      *string    `json:"city"`
	State     *string    `json:"state"`
	StartedAt *date.Date `json:"started_at"`
	EndedAt   *date.Date `json:"ended_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Subject    *Subject            `json:"subject,omitzero" model:"belongs_to"`
	Highlights []EmployerHighlight `json:"highlights,omitzero" model:"has_many"`
}

func (e Employer) IsCurrent() bool {
	return e.EndedAt == nil
}

func EmployerSearch(term string) func(*model.Builder[Employer]) *model.Builder[Employer] {
	return func(q *model.Builder[Employer]) *model.Builder[Employer] {
		pattern := "%" + term + "%"

		return q.WhereGroup(func(q *model.Builder[Employer]) *model.Builder[Employer] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("city", pattern, false).
				OrWhereLike("state", pattern, false)
		})
	}
}
