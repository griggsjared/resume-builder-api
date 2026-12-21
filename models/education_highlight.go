package models

import (
	"time"

	"go.laravel.com/model"
	"uuid"
)

type EducationHighlight struct {
	ID          uuid.UUID  `json:"id"`
	EducationID *uuid.UUID `json:"education_id"`
	Content     string     `json:"content"`
	Sort        int64      `json:"sort"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Education *Education `json:"education,omitzero" model:"belongs_to"`
}

func EducationHighlightSearch(term string) func(*model.Builder[EducationHighlight]) *model.Builder[EducationHighlight] {
	return func(q *model.Builder[EducationHighlight]) *model.Builder[EducationHighlight] {
		return q.WhereLike("content", "%"+term+"%", false)
	}
}
