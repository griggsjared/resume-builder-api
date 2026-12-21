package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/apitokens"
	"app/handlers/apidata"
	"app/models"
	"app/services"
)

type indexQuery struct {
	Search  *string `json:"search"`
	Order   *string `json:"order"`
	OrderBy *string `json:"order_by"`
	PerPage *int64  `json:"per_page"`
	Role    *string `json:"role"`
}

func (q indexQuery) perPage() int {
	if q.PerPage == nil || *q.PerPage < 1 {
		if q.PerPage != nil {
			return 1
		}

		return 20
	}

	return int(*q.PerPage)
}

func (q indexQuery) desc() bool {
	return q.Order != nil && *q.Order == "desc"
}

type StoreUser struct {
	Email    string           `json:"email" transform:"lowercase"`
	Password string           `json:"password"`
	Role     *models.UserRole `json:"role"`
}

func (StoreUser) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.CreateUser())
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(255), hash.Password),
		rule.Field(&f.Role, rule.In("admin", "basic")),
	)
}

type UpdateUser struct {
	Email    string                                 `json:"email" transform:"lowercase"`
	Password validation.Sometimes[*string]          `json:"password"`
	Role     validation.Sometimes[*models.UserRole] `json:"role"`
}

func (UpdateUser) Authorize(r *web.Request) error {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateUser(&target))
}

func (f *UpdateUser) Rules(r *web.Request) (validation.Rules, error) {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(&target)),
		rule.Field(&f.Password, rule.Min(8), rule.Max(255), hash.Password),
		rule.Field(&f.Role, rule.In("admin", "basic")),
	), nil
}

func Index(r *web.Request) *web.Response {
	current := models.CurrentUser(r)

	if err := auth.Authorize(r, models.ViewAnyUsers()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[indexQuery]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]()
	if filters.Search != nil && *filters.Search != "" {
		query = query.Scope(models.UserSearch(*filters.Search))
	}

	if !current.IsAdmin() {
		query = query.WhereEq("id", current.ID)
	}

	if filters.Role != nil && *filters.Role != "" {
		query = query.WhereEq("role", models.UserRole(*filters.Role))
	}

	desc := filters.desc()
	orderBy := ""
	if filters.OrderBy != nil {
		orderBy = *filters.OrderBy
	}

	switch orderBy {
	case "email":
		if desc {
			query = query.OrderByDesc("email")
		} else {
			query = query.OrderBy("email")
		}
	case "role":
		if desc {
			query = query.OrderByDesc("role")
		} else {
			query = query.OrderBy("role")
		}
	case "updated_at":
		if desc {
			query = query.OrderByDesc("updated_at")
		} else {
			query = query.OrderBy("updated_at")
		}
	default:
		if desc {
			query = query.OrderByDesc("created_at")
		} else {
			query = query.OrderBy("created_at")
		}
	}

	paginator, err := query.Paginate(r, r.Page(filters.perPage()))
	if err != nil {
		return web.Fail(err)
	}

	mapped := paginator.Map(func(user models.User) apidata.UserData {
		return apidata.UserDataFrom(&user)
	}).WithQueryString()

	return web.JSON(apidata.PaginatedFrom(mapped))
}

func Show(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewUser(&target)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.UserDataFrom(&target))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.RoleBasic
	canChangeRole, err := auth.Can(r, models.ChangeUserRole())
	if err != nil {
		return web.Fail(err)
	}

	if canChangeRole && form.Role != nil {
		role = *form.Role
	}

	password := form.Password
	created, err := services.From(r).Users.Upsert(r, services.UserInput{
		Email:    form.Email,
		Role:     role,
		Password: &password,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(apidata.UserDataFrom(&created))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	role := target.Role
	canChangeRole, err := auth.Can(r, models.ChangeUserRole())
	if err != nil {
		return web.Fail(err)
	}

	if canChangeRole && form.Role.Present && form.Role.Value != nil {
		role = *form.Role.Value
	}

	passwordChanged := form.Password.Present && form.Password.Value != nil

	var password *string
	if passwordChanged {
		value := *form.Password.Value
		password = &value
	}

	var keepToken *models.ApiToken
	if passwordChanged {
		token, err := apitokens.CurrentToken(r, r.BearerToken())
		if err != nil {
			return web.Fail(err)
		}

		keepToken = token
	}

	updated, err := services.From(r).Users.Upsert(r, services.UserInput{
		ID:       &target.ID,
		Email:    form.Email,
		Role:     role,
		Password: password,
	})
	if err != nil {
		return web.Fail(err)
	}

	if passwordChanged {
		var except *uuid.UUID
		if keepToken != nil {
			id := keepToken.ID
			except = &id
		}

		if err := services.From(r).AccessTokens.RevokeAllForUser(r, updated.ID, except); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(apidata.UserDataFrom(&updated))
}

func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Users.Delete(r, &target); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
