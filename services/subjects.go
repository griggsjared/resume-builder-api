package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type SubjectHighlightInput struct {
	ID        *uuid.UUID
	SubjectID *uuid.UUID
	Content   string
	Sort      *int64
}

type SubjectInput struct {
	ID          *uuid.UUID
	UserID      **uuid.UUID
	FirstName   string
	LastName    *string
	Title       *string
	City        *string
	State       *string
	PhoneNumber *string
	Email       *string
	Overview    *string
	Highlights  []SubjectHighlightInput
	Skills      []SkillInput
	Employers   []EmployerInput
	Education   []EducationInput
}

type SubjectsService struct{}

func (SubjectsService) Upsert(ctx context.Context, input SubjectInput) (models.Subject, error) {
	var subject models.Subject

	if input.ID != nil {
		existing, err := model.Find[models.Subject](ctx, *input.ID)
		if err == nil {
			values := db.Values{
				"first_name":   input.FirstName,
				"last_name":    input.LastName,
				"title":        input.Title,
				"city":         input.City,
				"state":        input.State,
				"phone_number": input.PhoneNumber,
				"email":        input.Email,
				"overview":     input.Overview,
			}
			if input.UserID != nil {
				values["user_id"] = *input.UserID
			}

			if err := model.Update(ctx, &existing, values); err != nil {
				return models.Subject{}, err
			}

			subject = existing
		} else if !db.IsNotFound(err) {
			return models.Subject{}, err
		}
	}

	if subject.ID == uuid.Nil() {
		var userID *uuid.UUID
		if input.UserID != nil {
			userID = *input.UserID
		}

		subject = models.Subject{
			UserID:      userID,
			FirstName:   input.FirstName,
			LastName:    input.LastName,
			Title:       input.Title,
			City:        input.City,
			State:       input.State,
			PhoneNumber: input.PhoneNumber,
			Email:       input.Email,
			Overview:    input.Overview,
		}

		if err := model.Create(ctx, &subject); err != nil {
			return models.Subject{}, err
		}
	}

	if input.Highlights != nil {
		if err := (SubjectsService{}).syncHighlights(ctx, &subject, input.Highlights); err != nil {
			return models.Subject{}, err
		}
	}

	if input.Skills != nil {
		if err := (SubjectsService{}).syncSkills(ctx, &subject, input.Skills); err != nil {
			return models.Subject{}, err
		}
	}

	if input.Employers != nil {
		if err := (SubjectsService{}).syncEmployers(ctx, &subject, input.Employers); err != nil {
			return models.Subject{}, err
		}
	}

	if input.Education != nil {
		if err := (SubjectsService{}).syncEducations(ctx, &subject, input.Education); err != nil {
			return models.Subject{}, err
		}
	}

	return subject, nil
}

func (SubjectsService) Delete(ctx context.Context, subject *models.Subject) error {
	highlights, err := model.Related[models.SubjectHighlight](subject, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range highlights {
		if err := (SubjectsService{}).DeleteHighlight(ctx, &highlights[i]); err != nil {
			return err
		}
	}

	skills, err := model.Related[models.Skill](subject, "skills").Get(ctx)
	if err != nil {
		return err
	}

	for i := range skills {
		if err := (SkillsService{}).Delete(ctx, &skills[i]); err != nil {
			return err
		}
	}

	employers, err := model.Related[models.Employer](subject, "employers").Get(ctx)
	if err != nil {
		return err
	}

	for i := range employers {
		if err := (EmployersService{}).Delete(ctx, &employers[i]); err != nil {
			return err
		}
	}

	education, err := model.Related[models.Education](subject, "education").Get(ctx)
	if err != nil {
		return err
	}

	for i := range education {
		if err := (EducationsService{}).Delete(ctx, &education[i]); err != nil {
			return err
		}
	}

	return model.Delete(ctx, subject)
}

func (SubjectsService) UpsertHighlight(ctx context.Context, input SubjectHighlightInput) (models.SubjectHighlight, error) {
	sort := int64(9999)
	if input.Sort != nil {
		sort = *input.Sort
	}

	if input.ID != nil {
		highlight, err := model.Find[models.SubjectHighlight](ctx, *input.ID)
		if err == nil {
			if err := model.Update(ctx, &highlight, db.Values{
				"subject_id": input.SubjectID,
				"content":    input.Content,
				"sort":       sort,
			}); err != nil {
				return models.SubjectHighlight{}, err
			}

			return highlight, nil
		}

		if !db.IsNotFound(err) {
			return models.SubjectHighlight{}, err
		}
	}

	highlight := models.SubjectHighlight{SubjectID: input.SubjectID, Content: input.Content, Sort: sort}

	if err := model.Create(ctx, &highlight); err != nil {
		return models.SubjectHighlight{}, err
	}

	return highlight, nil
}

func (SubjectsService) DeleteHighlight(ctx context.Context, highlight *models.SubjectHighlight) error {
	return model.Delete(ctx, highlight)
}

func (SubjectsService) syncHighlights(ctx context.Context, subject *models.Subject, highlights []SubjectHighlightInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range highlights {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.SubjectHighlight](subject, "highlights").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (SubjectsService{}).DeleteHighlight(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range highlights {
		highlights[i].SubjectID = &subject.ID

		if _, err := (SubjectsService{}).UpsertHighlight(ctx, highlights[i]); err != nil {
			return err
		}
	}

	return nil
}

func (SubjectsService) syncSkills(ctx context.Context, subject *models.Subject, skills []SkillInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range skills {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.Skill](subject, "skills").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (SkillsService{}).Delete(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range skills {
		skills[i].SubjectID = &subject.ID

		if _, err := (SkillsService{}).Upsert(ctx, skills[i]); err != nil {
			return err
		}
	}

	return nil
}

func (SubjectsService) syncEmployers(ctx context.Context, subject *models.Subject, employers []EmployerInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range employers {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.Employer](subject, "employers").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (EmployersService{}).Delete(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range employers {
		employers[i].SubjectID = &subject.ID

		if _, err := (EmployersService{}).Upsert(ctx, employers[i]); err != nil {
			return err
		}
	}

	return nil
}

func (SubjectsService) syncEducations(ctx context.Context, subject *models.Subject, education []EducationInput) error {
	keep := map[uuid.UUID]bool{}
	for _, input := range education {
		if input.ID != nil {
			keep[*input.ID] = true
		}
	}

	existing, err := model.Related[models.Education](subject, "education").Get(ctx)
	if err != nil {
		return err
	}

	for i := range existing {
		if !keep[existing[i].ID] {
			if err := (EducationsService{}).Delete(ctx, &existing[i]); err != nil {
				return err
			}
		}
	}

	for i := range education {
		education[i].SubjectID = &subject.ID

		if _, err := (EducationsService{}).Upsert(ctx, education[i]); err != nil {
			return err
		}
	}

	return nil
}
