package services

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type EmployerHighlightInput struct {
	ID         *uuid.UUID
	EmployerID *uuid.UUID
	Content    string
	Sort       *int64
}

type EmployerInput struct {
	ID         *uuid.UUID
	SubjectID  *uuid.UUID
	Name       string
	City       *string
	State      *string
	StartedAt  *date.Date
	EndedAt    *date.Date
	Highlights []EmployerHighlightInput
}

type EmployersService struct{}

func (EmployersService) Upsert(ctx context.Context, input EmployerInput) (models.Employer, error) {
	var employer models.Employer

	if input.ID != nil {
		existing, err := model.Find[models.Employer](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &existing, db.Values{
				"subject_id": input.SubjectID,
				"name":       input.Name,
				"city":       input.City,
				"state":      input.State,
				"started_at": input.StartedAt,
				"ended_at":   input.EndedAt,
			}); err != nil {
				return models.Employer{}, err
			}

			employer = existing
		} else if !db.IsNotFound(err) {
			return models.Employer{}, err
		}
	}

	if employer.ID == uuid.Nil() {
		employer = models.Employer{
			SubjectID: input.SubjectID,
			Name:      input.Name,
			City:      input.City,
			State:     input.State,
			StartedAt: input.StartedAt,
			EndedAt:   input.EndedAt,
		}

		if err := model.Create(ctx, &employer); err != nil {
			return models.Employer{}, err
		}
	}

	if input.Highlights != nil {
		if err := (EmployersService{}).syncHighlights(ctx, &employer, input.Highlights); err != nil {
			return models.Employer{}, err
		}
	}

	return employer, nil
}

func (EmployersService) Delete(ctx context.Context, employer *models.Employer) error {
	highlights, err := model.Related[models.EmployerHighlight](employer, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range highlights {
		if err := (EmployersService{}).DeleteHighlight(ctx, &highlights[i]); err != nil {
			return err
		}
	}

	return model.Delete(ctx, employer)
}

func (EmployersService) UpsertHighlight(ctx context.Context, input EmployerHighlightInput) (models.EmployerHighlight, error) {
	sort := int64(9999)
	if input.Sort != nil {
		sort = *input.Sort
	}

	if input.ID != nil {
		highlight, err := model.Find[models.EmployerHighlight](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &highlight, db.Values{
				"employer_id": input.EmployerID,
				"content":     input.Content,
				"sort":        sort,
			}); err != nil {
				return models.EmployerHighlight{}, err
			}

			return highlight, nil
		}

		if !db.IsNotFound(err) {
			return models.EmployerHighlight{}, err
		}
	}

	highlight := models.EmployerHighlight{EmployerID: input.EmployerID, Content: input.Content, Sort: sort}

	if err := model.Create(ctx, &highlight); err != nil {
		return models.EmployerHighlight{}, err
	}

	return highlight, nil
}

func (EmployersService) DeleteHighlight(ctx context.Context, highlight *models.EmployerHighlight) error {
	return model.Delete(ctx, highlight)
}

func (EmployersService) syncHighlights(ctx context.Context, employer *models.Employer, highlights []EmployerHighlightInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range highlights {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.EmployerHighlight](employer, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (EmployersService{}).DeleteHighlight(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range highlights {
		highlights[i].EmployerID = &employer.ID

		if _, err := (EmployersService{}).UpsertHighlight(ctx, highlights[i]); err != nil {
			return err
		}
	}

	return nil
}
