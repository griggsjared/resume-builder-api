package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type SkillInput struct {
	ID        *uuid.UUID
	SubjectID *uuid.UUID
	Name      string
	Category  *string
	Sort      *int64
}

type SkillsService struct{}

func (SkillsService) Upsert(ctx context.Context, input SkillInput) (models.Skill, error) {
	sort := int64(9999)
	if input.Sort != nil {
		sort = *input.Sort
	}

	if input.ID != nil {
		skill, err := model.Find[models.Skill](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &skill, db.Values{
				"subject_id": input.SubjectID,
				"name":       input.Name,
				"category":   input.Category,
				"sort":       sort,
			}); err != nil {
				return models.Skill{}, err
			}

			return skill, nil
		}

		if !db.IsNotFound(err) {
			return models.Skill{}, err
		}
	}

	skill := models.Skill{SubjectID: input.SubjectID, Name: input.Name, Category: input.Category, Sort: sort}

	if err := model.Create(ctx, &skill); err != nil {
		return models.Skill{}, err
	}

	return skill, nil
}

func (SkillsService) Delete(ctx context.Context, skill *models.Skill) error {
	return model.Delete(ctx, skill)
}
