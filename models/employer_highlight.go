package models

import (
	"time"

	"go.laravel.com/model"
	"uuid"
)

type EmployerHighlight struct {
	ID         uuid.UUID  `json:"id"`
	EmployerID *uuid.UUID `json:"employer_id"`
	Content    string     `json:"content"`
	Sort       int64      `json:"sort"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Employer *Employer `json:"employer,omitzero" model:"belongs_to"`
}

func EmployerHighlightSearch(term string) func(*model.Builder[EmployerHighlight]) *model.Builder[EmployerHighlight] {
	return func(q *model.Builder[EmployerHighlight]) *model.Builder[EmployerHighlight] {
		return q.WhereLike("content", "%"+term+"%", false)
	}
}
