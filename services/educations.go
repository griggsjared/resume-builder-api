package services

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type EducationHighlightInput struct {
	ID          *uuid.UUID
	EducationID *uuid.UUID
	Content     string
	Sort        *int64
}

type EducationInput struct {
	ID                *uuid.UUID
	SubjectID         *uuid.UUID
	Name              string
	City              *string
	State             *string
	MajorDegree       *string
	EarnedMajorDegree bool
	MinorDegree       *string
	EarnedMinorDegree bool
	StartedAt         *date.Date
	EndedAt           *date.Date
	Highlights        []EducationHighlightInput
}

type EducationsService struct{}

func (EducationsService) Upsert(ctx context.Context, input EducationInput) (models.Education, error) {
	var education models.Education

	if input.ID != nil {
		existing, err := model.Find[models.Education](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &existing, db.Values{
				"subject_id":          input.SubjectID,
				"name":                input.Name,
				"city":                input.City,
				"state":               input.State,
				"major_degree":        input.MajorDegree,
				"earned_major_degree": input.EarnedMajorDegree,
				"minor_degree":        input.MinorDegree,
				"earned_minor_degree": input.EarnedMinorDegree,
				"started_at":          input.StartedAt,
				"ended_at":            input.EndedAt,
			}); err != nil {
				return models.Education{}, err
			}

			education = existing
		} else if !db.IsNotFound(err) {
			return models.Education{}, err
		}
	}

	if education.ID == uuid.Nil() {
		education = models.Education{
			SubjectID:         input.SubjectID,
			Name:              input.Name,
			City:              input.City,
			State:             input.State,
			MajorDegree:       input.MajorDegree,
			EarnedMajorDegree: input.EarnedMajorDegree,
			MinorDegree:       input.MinorDegree,
			EarnedMinorDegree: input.EarnedMinorDegree,
			StartedAt:         input.StartedAt,
			EndedAt:           input.EndedAt,
		}

		if err := model.Create(ctx, &education); err != nil {
			return models.Education{}, err
		}
	}

	if input.Highlights != nil {
		if err := (EducationsService{}).syncHighlights(ctx, &education, input.Highlights); err != nil {
			return models.Education{}, err
		}
	}

	return education, nil
}

func (EducationsService) Delete(ctx context.Context, education *models.Education) error {
	highlights, err := model.Related[models.EducationHighlight](education, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range highlights {
		if err := (EducationsService{}).DeleteHighlight(ctx, &highlights[i]); err != nil {
			return err
		}
	}

	return model.Delete(ctx, education)
}

func (EducationsService) UpsertHighlight(ctx context.Context, input EducationHighlightInput) (models.EducationHighlight, error) {
	sort := int64(9999)
	if input.Sort != nil {
		sort = *input.Sort
	}

	if input.ID != nil {
		highlight, err := model.Find[models.EducationHighlight](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &highlight, db.Values{
				"education_id": input.EducationID,
				"content":      input.Content,
				"sort":         sort,
			}); err != nil {
				return models.EducationHighlight{}, err
			}

			return highlight, nil
		}

		if !db.IsNotFound(err) {
			return models.EducationHighlight{}, err
		}
	}

	highlight := models.EducationHighlight{EducationID: input.EducationID, Content: input.Content, Sort: sort}

	if err := model.Create(ctx, &highlight); err != nil {
		return models.EducationHighlight{}, err
	}

	return highlight, nil
}

func (EducationsService) DeleteHighlight(ctx context.Context, highlight *models.EducationHighlight) error {
	return model.Delete(ctx, highlight)
}

func (EducationsService) syncHighlights(ctx context.Context, education *models.Education, highlights []EducationHighlightInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range highlights {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.EducationHighlight](education, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (EducationsService{}).DeleteHighlight(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range highlights {
		highlights[i].EducationID = &education.ID

		if _, err := (EducationsService{}).UpsertHighlight(ctx, highlights[i]); err != nil {
			return err
		}
	}

	return nil
}
