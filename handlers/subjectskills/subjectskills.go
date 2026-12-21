package subjectskills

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

type StoreSkill struct {
	Name     string  `json:"name"`
	Category *string `json:"category"`
	Sort     *int64  `json:"sort"`
}

func (StoreSkill) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *StoreSkill) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Sort, rule.Min(0), rule.Max(9999)),
	)
}

type UpdateSkill struct {
	Name     string                        `json:"name"`
	Category validation.Sometimes[*string] `json:"category"`
	Sort     validation.Sometimes[*int64]  `json:"sort"`
}

func (UpdateSkill) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *UpdateSkill) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Sort, rule.Min(0), rule.Max(9999)),
	)
}

func subjectFromRoute(r *web.Request) (models.Subject, error) {
	return model.FromRoute[models.Subject](r, "subject")
}

func skillFromRoute(r *web.Request, subject *models.Subject) (models.Skill, error) {
	return model.Related[models.Skill](subject, "skills").FromRoute(r, "skill")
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

	query := model.Related[models.Skill](&subject, "skills")
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.SkillSearch(term))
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
	case "name":
		order("name")
	case "category":
		order("category")
	default:
		order("sort")
	}

	paginator, err := query.Paginate(r, r.Page(filters.PerPageValue()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(skill models.Skill) apidata.SkillData {
		return apidata.SkillDataFrom(&skill)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	skill, err := skillFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.SkillDataFrom(&skill))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSkill]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	created, err := services.From(r).Skills.Upsert(r, services.SkillInput{
		SubjectID: &subject.ID,
		Name:      form.Name,
		Category:  form.Category,
		Sort:      form.Sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.SkillDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSkill]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	skill, err := skillFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	category := skill.Category
	if form.Category.Present {
		category = form.Category.Value
	}

	var sort *int64
	if form.Sort.Present {
		sort = form.Sort.Value
	} else {
		value := skill.Sort
		sort = &value
	}

	updated, err := services.From(r).Skills.Upsert(r, services.SkillInput{
		ID:        &skill.ID,
		SubjectID: skill.SubjectID,
		Name:      form.Name,
		Category:  category,
		Sort:      sort,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.SkillDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, err := subjectFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	skill, err := skillFromRoute(r, &subject)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Skills.Delete(r, &skill); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
