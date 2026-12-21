package models

import (
	"time"

	"go.laravel.com/model"
	"uuid"
)

type Skill struct {
	ID        uuid.UUID  `json:"id"`
	SubjectID *uuid.UUID `json:"subject_id"`
	Name      string     `json:"name"`
	Category  *string    `json:"category"`
	Sort      int64      `json:"sort"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

func SkillSearch(term string) func(*model.Builder[Skill]) *model.Builder[Skill] {
	return func(q *model.Builder[Skill]) *model.Builder[Skill] {
		pattern := "%" + term + "%"

		return q.WhereGroup(func(q *model.Builder[Skill]) *model.Builder[Skill] {
			return q.WhereLike("name", pattern, false).OrWhereLike("category", pattern, false)
		})
	}
}
