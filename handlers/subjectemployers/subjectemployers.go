package subjectemployers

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

type StoreEmployer struct {
	Name      string     `json:"name"`
	City      string     `json:"city"`
	State     string     `json:"state"`
	StartedAt *date.Date `json:"started_at"`
	EndedAt   *date.Date `json:"ended_at"`
}

func (StoreEmployer) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *StoreEmployer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.City, rule.Required),
		rule.Field(&f.State, rule.Required),
		rule.Field(&f.StartedAt, rule.Date),
		rule.Field(&f.EndedAt, rule.Date, rule.After(&f.StartedAt)),
	)
}

type UpdateEmployer struct {
	Name      string                           `json:"name"`
	City      string                           `json:"city"`
	State     string                           `json:"state"`
	StartedAt validation.Sometimes[*date.Date] `json:"started_at"`
	EndedAt   validation.Sometimes[*date.Date] `json:"ended_at"`
}

func (UpdateEmployer) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *UpdateEmployer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.City, rule.Required),
		rule.Field(&f.State, rule.Required),
		rule.Field(&f.StartedAt, rule.Date),
		rule.Field(&f.EndedAt, rule.Date, rule.After(&f.StartedAt)),
	)
}

func subjectFromRoute(r *web.Request) (models.Subject, error) {
	return model.FromRoute[models.Subject](r, "subject")
}

func employerFromRoute(r *web.Request, subject *models.Subject) (models.Employer, error) {
	return model.Related[models.Employer](subject, "employers").FromRoute(r, "employer")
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

	query := model.Related[models.Employer](&subject, "employers")
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.EmployerSearch(term))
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
	case "name", "city", "state", "started_at", "ended_at":
		order(filters.OrderByValue())
	default:
		order("name")
	}

	paginator, err := query.Paginate(r, r.Page(filters.PerPageValue()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(employer models.Employer) apidata.EmployerData {
		return apidata.EmployerDataFrom(&employer)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	employer, err := employerFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EmployerDataFrom(&employer))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreEmployer]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	city := form.City
	state := form.State
	created, err := services.From(r).Employers.Upsert(r, services.EmployerInput{
		SubjectID: &subject.ID,
		Name:      form.Name,
		City:      &city,
		State:     &state,
		StartedAt: form.StartedAt,
		EndedAt:   form.EndedAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.EmployerDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateEmployer]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	employer, err := employerFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	startedAt := employer.StartedAt
	if form.StartedAt.Present {
		startedAt = form.StartedAt.Value
	}

	endedAt := employer.EndedAt
	if form.EndedAt.Present {
		endedAt = form.EndedAt.Value
	}

	city := form.City
	state := form.State
	updated, err := services.From(r).Employers.Upsert(r, services.EmployerInput{
		ID:        &employer.ID,
		SubjectID: employer.SubjectID,
		Name:      form.Name,
		City:      &city,
		State:     &state,
		StartedAt: startedAt,
		EndedAt:   endedAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EmployerDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	employer, err := employerFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Employers.Delete(r, &employer); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
