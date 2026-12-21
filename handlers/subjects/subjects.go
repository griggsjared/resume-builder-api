package subjects

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/handlers/apidata"
	"app/models"
	"app/services"
)

type StoreSubject struct {
	FirstName   string     `json:"first_name"`
	LastName    *string    `json:"last_name"`
	Title       *string    `json:"title"`
	City        *string    `json:"city"`
	State       *string    `json:"state"`
	PhoneNumber *string    `json:"phone_number"`
	Email       *string    `json:"email"`
	Overview    *string    `json:"overview"`
	User        *uuid.UUID `json:"user"`
}

func (StoreSubject) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.CreateSubject())
}

func (f *StoreSubject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Max(255)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.State, rule.Max(255)),
		rule.Field(&f.PhoneNumber, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.User, model.Exists[models.User]()),
	)
}

type UpdateSubject struct {
	FirstName   string                           `json:"first_name"`
	LastName    validation.Sometimes[*string]    `json:"last_name"`
	Title       validation.Sometimes[*string]    `json:"title"`
	City        validation.Sometimes[*string]    `json:"city"`
	State       validation.Sometimes[*string]    `json:"state"`
	PhoneNumber validation.Sometimes[*string]    `json:"phone_number"`
	Email       validation.Sometimes[*string]    `json:"email"`
	Overview    validation.Sometimes[*string]    `json:"overview"`
	User        validation.Sometimes[*uuid.UUID] `json:"user"`
}

func (UpdateSubject) Authorize(r *web.Request) error {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateSubject(&subject))
}

func (f *UpdateSubject) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Max(255)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.State, rule.Max(255)),
		rule.Field(&f.PhoneNumber, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.User, model.Exists[models.User]()),
	)
}

func Index(r *web.Request) *web.Response {
	current := models.CurrentUser(r)

	if err := auth.Authorize(r, models.ViewAnySubjects()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[apidata.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Subject]().Scope(models.SubjectAuthorized(current))
	if term := filters.SearchTerm(); term != "" {
		query = query.Scope(models.SubjectSearch(term))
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
	case "first_name":
		order("first_name")
	case "last_name":
		order("last_name")
	case "title":
		order("title")
	case "email":
		order("email")
	case "phone":
		order("phone_number")
	case "city":
		order("city")
	case "state":
		order("state")
	default:
		if desc {
			query = query.OrderByDesc("last_name").OrderByDesc("first_name")
		} else {
			query = query.OrderBy("last_name").OrderBy("first_name")
		}
	}

	paginator, err := query.Paginate(r, r.Page(filters.PerPageValue()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(subject models.Subject) apidata.SubjectData {
		return apidata.SubjectDataFrom(&subject)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.SubjectDataFrom(&subject))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSubject]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	userID := current.ID

	canAssign, err := auth.Can(r, models.AssignSubjectUser())
	if err != nil {
		return web.Fail(err)
	}

	if canAssign && form.User != nil {
		userID = *form.User
	}

	assigned := &userID
	created, err := services.From(r).Subjects.Upsert(r, services.SubjectInput{
		UserID:      &assigned,
		FirstName:   form.FirstName,
		LastName:    form.LastName,
		Title:       form.Title,
		City:        form.City,
		State:       form.State,
		PhoneNumber: form.PhoneNumber,
		Email:       form.Email,
		Overview:    form.Overview,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.SubjectDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSubject]()
	if err != nil {
		return web.Fail(err)
	}

	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}

	userID := subject.UserID
	canAssign, err := auth.Can(r, models.AssignSubjectUser())
	if err != nil {
		return web.Fail(err)
	}

	if form.User.Present && canAssign {
		userID = form.User.Value
	}

	lastName := subject.LastName
	if form.LastName.Present {
		lastName = form.LastName.Value
	}

	title := subject.Title
	if form.Title.Present {
		title = form.Title.Value
	}

	city := subject.City
	if form.City.Present {
		city = form.City.Value
	}

	state := subject.State
	if form.State.Present {
		state = form.State.Value
	}

	phoneNumber := subject.PhoneNumber
	if form.PhoneNumber.Present {
		phoneNumber = form.PhoneNumber.Value
	}

	email := subject.Email
	if form.Email.Present {
		email = form.Email.Value
	}

	overview := subject.Overview
	if form.Overview.Present {
		overview = form.Overview.Value
	}

	updated, err := services.From(r).Subjects.Upsert(r, services.SubjectInput{
		ID:          &subject.ID,
		UserID:      &userID,
		FirstName:   form.FirstName,
		LastName:    lastName,
		Title:       title,
		City:        city,
		State:       state,
		PhoneNumber: phoneNumber,
		Email:       email,
		Overview:    overview,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.SubjectDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteSubject(&subject)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Subjects.Delete(r, &subject); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
