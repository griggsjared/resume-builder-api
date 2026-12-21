package auth

import (
	"errors"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/apidata"
	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type Register struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(255), hash.Password),
	)
}

func LoginHandler(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany)
		}

		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	found, err := auth.Found(&user, err)
	if err != nil {
		return web.Fail(err)
	}

	matches := false
	if found != nil {
		matches = hash.Check(form.Password, found.Password)
	} else {
		// Spend the same bcrypt time whether or not the account exists, so failed
		// logins can't be used to enumerate registered emails.
		_, _ = hash.Make(r, form.Password)
	}

	if !matches {
		_ = rate.Hit(r, key, limit)
		slog.InfoContext(r, "failed login attempt", "email", form.Email)

		return web.Invalid("email", "Login credentials were incorrect.")
	}

	if hash.NeedsRehash(r, found.Password) {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}

		if err := model.Update(r, found, db.Values{"password": hashed}); err != nil {
			return web.Fail(err)
		}
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	expiresAt := apitokens.TokenExpiry(r)
	token, plainText, err := services.From(r).AccessTokens.Generate(r, found, "login-token", &expiresAt)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.AccessTokenDataFrom(r, &token, plainText))
}

func RegisterHandler(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	password := form.Password
	user, err := services.From(r).Users.Upsert(r, services.UserInput{
		Email:    form.Email,
		Role:     models.RoleBasic,
		Password: &password,
	})
	if err != nil {
		return web.Fail(err)
	}

	expiresAt := apitokens.TokenExpiry(r)
	token, plainText, err := services.From(r).AccessTokens.Generate(r, &user, "login-token", &expiresAt)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(apidata.AccessTokenDataFrom(r, &token, plainText))
}

func UserHandler(r *web.Request) *web.Response {
	return web.JSON(apidata.UserDataFrom(models.CurrentUser(r)))
}

func Refresh(r *web.Request) *web.Response {
	token, err := apitokens.CurrentToken(r, r.BearerToken())
	if err != nil {
		return web.Fail(err)
	}

	if token == nil {
		return web.Abort(401)
	}

	newToken, plainText, err := services.From(r).AccessTokens.Refresh(r, token)
	if err != nil {
		return web.Fail(err)
	}

	if newToken == nil {
		return web.Invalid("access_token", "The current access token cannot be refreshed.")
	}

	return web.JSON(apidata.AccessTokenDataFrom(r, newToken, plainText))
}

func Logout(r *web.Request) *web.Response {
	token, err := apitokens.CurrentToken(r, r.BearerToken())
	if err != nil {
		return web.Fail(err)
	}

	if token == nil {
		return web.Abort(401)
	}

	if token.ExpiresAt == nil {
		return web.Invalid("token", "The current access token cannot be used to logout.")
	}

	if err := services.From(r).AccessTokens.Delete(r, token); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Ok"})
}
