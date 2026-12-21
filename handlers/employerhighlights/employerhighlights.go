package employerhighlights

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apidata"
	"app/models"
	"app/services"
)

type StoreHighlight struct {
	Content string `json:"content"`
	Sort    *int64 `json:"sort"`
}

func (StoreHighlight) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *StoreHighlight) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Sort, rule.Min(0), rule.Max(9999)),
	)
}

type UpdateHighlight struct {
	Content string                       `json:"content"`
	Sort    validation.Sometimes[*int64] `json:"sort"`
}

func (UpdateHighlight) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *UpdateHighlight) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Sort, rule.Min(0), rule.Max(9999)),
	)
}

func parentsFromRoute(r *web.Request) (models.Subject, models.Employer, error) {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return subject, models.Employer{}, err
	}

	employer, err := model.Related[models.Employer](&subject, "employers").FromRoute(r, "employer")

	return subject, employer, err
}

func highlightFromRoute(r *web.Request, employer *models.Employer) (models.EmployerHighlight, error) {
	return model.Related[models.EmployerHighlight](employer, "highlights").FromRoute(r, "employer_highlight")
}

func Index(r *web.Request) *web.Response {
	subject, employer, err := parentsFromRoute(r)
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

	query := model.Related[models.EmployerHighlight](&employer, "highlights")
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.EmployerHighlightSearch(term))
	}

	if filters.Desc() {
		query = query.OrderByDesc("sort")
	} else {
		query = query.OrderBy("sort")
	}

	paginator, err := query.Paginate(r, r.Page(filters.PerPageValue()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(highlight models.EmployerHighlight) apidata.HighlightData {
		return apidata.EmployerHighlightDataFrom(&highlight)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, employer, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &employer)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EmployerHighlightDataFrom(&highlight))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreHighlight]()
	if err != nil {
		return web.Fail(err)
	}

	_, employer, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	created, err := services.From(r).Employers.UpsertHighlight(r, services.EmployerHighlightInput{
		EmployerID: &employer.ID,
		Content:    form.Content,
		Sort:       form.Sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.EmployerHighlightDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateHighlight]()
	if err != nil {
		return web.Fail(err)
	}

	_, employer, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &employer)
	if err != nil {
		return web.Fail(err)
	}

	var sort *int64
	if form.Sort.Present {
		sort = form.Sort.Value
	} else {
		value := highlight.Sort
		sort = &value
	}

	updated, err := services.From(r).Employers.UpsertHighlight(r, services.EmployerHighlightInput{
		ID:         &highlight.ID,
		EmployerID: highlight.EmployerID,
		Content:    form.Content,
		Sort:       sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EmployerHighlightDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, employer, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &employer)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Employers.DeleteHighlight(r, &highlight); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
