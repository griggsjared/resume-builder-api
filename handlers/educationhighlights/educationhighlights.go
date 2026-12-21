package educationhighlights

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

func parentsFromRoute(r *web.Request) (models.Subject, models.Education, error) {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return subject, models.Education{}, err
	}

	education, err := model.Related[models.Education](&subject, "education").FromRoute(r, "education")

	return subject, education, err
}

func highlightFromRoute(r *web.Request, education *models.Education) (models.EducationHighlight, error) {
	return model.Related[models.EducationHighlight](education, "highlights").FromRoute(r, "education_highlight")
}

func Index(r *web.Request) *web.Response {
	subject, education, err := parentsFromRoute(r)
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

	query := model.Related[models.EducationHighlight](&education, "highlights")
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.EducationHighlightSearch(term))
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

	mapped := paginator.Map(func(highlight models.EducationHighlight) apidata.HighlightData {
		return apidata.EducationHighlightDataFrom(&highlight)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, education, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &education)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EducationHighlightDataFrom(&highlight))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreHighlight]()
	if err != nil {
		return web.Fail(err)
	}

	_, education, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	created, err := services.From(r).Educations.UpsertHighlight(r, services.EducationHighlightInput{
		EducationID: &education.ID,
		Content:     form.Content,
		Sort:        form.Sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.EducationHighlightDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateHighlight]()
	if err != nil {
		return web.Fail(err)
	}

	_, education, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &education)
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

	updated, err := services.From(r).Educations.UpsertHighlight(r, services.EducationHighlightInput{
		ID:          &highlight.ID,
		EducationID: highlight.EducationID,
		Content:     form.Content,
		Sort:        sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.EducationHighlightDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, education, err := parentsFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	highlight, err := highlightFromRoute(r, &education)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Educations.DeleteHighlight(r, &highlight); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
