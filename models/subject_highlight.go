package models

import (
	"time"

	"go.laravel.com/model"
	"uuid"
)

type SubjectHighlight struct {
	ID        uuid.UUID  `json:"id"`
	SubjectID *uuid.UUID `json:"subject_id"`
	Content   string     `json:"content"`
	Sort      int64      `json:"sort"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

func SubjectHighlightSearch(term string) func(*model.Builder[SubjectHighlight]) *model.Builder[SubjectHighlight] {
	return func(q *model.Builder[SubjectHighlight]) *model.Builder[SubjectHighlight] {
		return q.WhereLike("content", "%"+term+"%", false)
	}
}
