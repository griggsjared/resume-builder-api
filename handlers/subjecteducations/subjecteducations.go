package subjecteducations

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apidata"
	"app/models"
	"app/services"
)

type StoreEducation struct {
	Name              string     `json:"name"`
	City              string     `json:"city"`
	State             string     `json:"state"`
	MajorDegree       *string    `json:"major_degree"`
	EarnedMajorDegree *bool      `json:"earned_major_degree"`
	MinorDegree       *string    `json:"minor_degree"`
	EarnedMinorDegree *bool      `json:"earned_minor_degree"`
	StartedAt         *date.Date `json:"started_at"`
	EndedAt           *date.Date `json:"ended_at"`
}

func (StoreEducation) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *StoreEducation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Required, rule.Max(255)),
		rule.Field(&f.MajorDegree, rule.Max(255)),
		rule.Field(&f.MinorDegree, rule.Max(255)),
		rule.Field(&f.StartedAt, rule.Date),
		rule.Field(&f.EndedAt, rule.Date, rule.After(&f.StartedAt)),
	)
}

type UpdateEducation struct {
	Name              string                           `json:"name"`
	City              string                           `json:"city"`
	State             string                           `json:"state"`
	MajorDegree       validation.Sometimes[*string]    `json:"major_degree"`
	EarnedMajorDegree validation.Sometimes[*bool]      `json:"earned_major_degree"`
	MinorDegree       validation.Sometimes[*string]    `json:"minor_degree"`
	EarnedMinorDegree validation.Sometimes[*bool]      `json:"earned_minor_degree"`
	StartedAt         validation.Sometimes[*date.Date] `json:"started_at"`
	EndedAt           validation.Sometimes[*date.Date] `json:"ended_at"`
}

func (UpdateEducation) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *UpdateEducation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Required, rule.Max(255)),
		rule.Field(&f.MajorDegree, rule.Max(255)),
		rule.Field(&f.MinorDegree, rule.Max(255)),
		rule.Field(&f.StartedAt, rule.Date),
		rule.Field(&f.EndedAt, rule.Date, rule.After(&f.StartedAt)),
	)
}

func subjectFromRoute(r *web.Request) (models.Subject, error) {
	return model.FromRoute[models.Subject](r, "subject")
}

func educationFromRoute(r *web.Request, subject *models.Subject) (models.Education, error) {
	return model.Related[models.Education](subject, "education").FromRoute(r, "education")
}

func Index(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[apidata.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Education](&subject, "education")
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.EducationSearch(term))
	}

	desc := filters.Desc()
	order := func(column string) {
		if desc {
			query = query.OrderByDesc(column)
		} else {
			query = query.OrderBy(column)
		}
	}

	switch filters.OrderByValue() {
	case "name", "city", "state", "major_degree", "minor_degree", "started_at", "ended_at":
		order(filters.OrderByValue())
	default:
		order("name")
	}

	paginator, err := query.Paginate(r, r.Page(filters.PerPageValue()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(education models.Education) apidata.EducationData {
		return apidata.EducationDataFrom(&education)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	education, err := educationFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EducationDataFrom(&education))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreEducation]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	city := form.City
	state := form.State
	earnedMajor := false
	if form.EarnedMajorDegree != nil {
		earnedMajor = *form.EarnedMajorDegree
	}

	earnedMinor := false
	if form.EarnedMinorDegree != nil {
		earnedMinor = *form.EarnedMinorDegree
	}

	created, err := services.From(r).Educations.Upsert(r, services.EducationInput{
		SubjectID:         &subject.ID,
		Name:              form.Name,
		City:              &city,
		State:             &state,
		MajorDegree:       form.MajorDegree,
		EarnedMajorDegree: earnedMajor,
		MinorDegree:       form.MinorDegree,
		EarnedMinorDegree: earnedMinor,
		StartedAt:         form.StartedAt,
		EndedAt:           form.EndedAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.EducationDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateEducation]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	education, err := educationFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	majorDegree := education.MajorDegree
	if form.MajorDegree.Present {
		majorDegree = form.MajorDegree.Value
	}

	minorDegree := education.MinorDegree
	if form.MinorDegree.Present {
		minorDegree = form.MinorDegree.Value
	}

	startedAt := education.StartedAt
	if form.StartedAt.Present {
		startedAt = form.StartedAt.Value
	}

	endedAt := education.EndedAt
	if form.EndedAt.Present {
		endedAt = form.EndedAt.Value
	}

	city := form.City
	state := form.State
	updated, err := services.From(r).Educations.Upsert(r, services.EducationInput{
		ID:                &education.ID,
		SubjectID:         education.SubjectID,
		Name:              form.Name,
		City:              &city,
		State:             &state,
		MajorDegree:       majorDegree,
		EarnedMajorDegree: education.EarnedMajorDegree,
		MinorDegree:       minorDegree,
		EarnedMinorDegree: education.EarnedMinorDegree,
		StartedAt:         startedAt,
		EndedAt:           endedAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EducationDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	education, err := educationFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Educations.Delete(r, &education); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
