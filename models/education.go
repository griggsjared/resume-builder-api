package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"uuid"
)

type Education struct {
	ID                uuid.UUID  `json:"id"`
	SubjectID         *uuid.UUID `json:"subject_id"`
	Name              string     `json:"name"`
	City              *string    `json:"city"`
	State             *string    `json:"state"`
	MajorDegree       *string    `json:"major_degree"`
	EarnedMajorDegree bool       `json:"earned_major_degree" db:",default"`
	MinorDegree       *string    `json:"minor_degree"`
	EarnedMinorDegree bool       `json:"earned_minor_degree" db:",default"`
	StartedAt         *date.Date `json:"started_at"`
	EndedAt           *date.Date `json:"ended_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Subject    *Subject             `json:"subject,omitzero" model:"belongs_to"`
	Highlights []EducationHighlight `json:"highlights,omitzero" model:"has_many"`
}

func (Education) TableName() string {
	return "education"
}

func (e Education) IsCurrent() bool {
	return e.EndedAt == nil
}

func (e Education) EarnedMajor() bool {
	return e.MajorDegree != nil
}

func (e Education) EarnedMinor() bool {
	return e.MinorDegree != nil
}

func EducationSearch(term string) func(*model.Builder[Education]) *model.Builder[Education] {
	return func(q *model.Builder[Education]) *model.Builder[Education] {
		pattern := "%" + term + "%"

		return q.WhereGroup(func(q *model.Builder[Education]) *model.Builder[Education] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("city", pattern, false).
				OrWhereLike("state", pattern, false).
				OrWhereLike("major_degree", pattern, false).
				OrWhereLike("minor_degree", pattern, false)
		})
	}
}
