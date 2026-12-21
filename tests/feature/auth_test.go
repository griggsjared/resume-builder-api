package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/apitokens"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	Type        string `json:"type"`
}

func TestLoginWithValidCredentialsIssuesToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "test@example.com" })

	response := client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "password",
	}).AssertOK()

	body := response.JSON[tokenResponse]()
	if body.AccessToken == "" || body.Type != "bearer" || body.ExpiresIn <= 0 || body.ExpiresIn > 3600 {
		t.Fatalf("unexpected token response: %+v", body)
	}

	client.AssertDatabaseCount("personal_access_tokens", 1)

	token, err := model.Query[models.ApiToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if token.TokenableID != user.ID {
		t.Fatalf("token belongs to %s, want %s", token.TokenableID, user.ID)
	}

	client.WithToken(body.AccessToken).GetJSON("/auth/user").AssertOK()
}

func TestLoginWithInvalidCredentialsFails(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "test@example.com" })

	client.PostJSON("/auth/login", map[string]any{
		"email": "text@example.com", "password": "bad-password",
	}).AssertUnprocessable().AssertInvalid("email").
		AssertInvalidMessage("email", "Login credentials were incorrect.")

	client.AssertDatabaseEmpty("personal_access_tokens")
}

func TestRegisterCreatesBasicUserAndToken(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/auth/register", map[string]any{
		"email": "test@example.com", "password": "password",
	}).AssertOK().AssertJSONPath("type", "bearer")

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com", "role": "basic"})
	client.AssertDatabaseCount("personal_access_tokens", 1)
}

func TestRegisterRejectsDuplicateEmailAndShortPassword(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "existing@example.com" })

	client.PostJSON("/auth/register", map[string]any{
		"email": "existing@example.com", "password": "Password",
	}).AssertUnprocessable().AssertInvalid("email")

	client.PostJSON("/auth/register", map[string]any{
		"email": "new@example.com", "password": "short",
	}).AssertUnprocessable().AssertInvalid("password")
}

func TestAuthenticatedUserCanBeRetrievedAndRequiresAuth(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Admin))

	plain := issueTestToken(t, client.Context(), &user, nil)

	client.WithToken(plain).GetJSON("/auth/user").AssertOK().AssertJSON(map[string]any{
		"id":    user.ID.String(),
		"email": user.Email,
		"role":  map[string]any{"value": "admin", "label": "Admin"},
	})

	client.GetJSON("/auth/user").AssertUnauthorized()
}

func TestTokenCanBeRefreshed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	expiry := apitokens.TokenExpiry(client.Context())
	plain := issueTestToken(t, client.Context(), &user, &expiry)

	body := client.WithToken(plain).PostJSON("/auth/refresh", nil).AssertOK().JSON[tokenResponse]()
	if body.AccessToken == "" {
		t.Fatal("refresh returned no access token")
	}

	client.WithToken(body.AccessToken).GetJSON("/auth/user").AssertOK()
	client.WithToken(plain).GetJSON("/auth/user").AssertUnauthorized()
}

func TestNeverExpiringTokenCannotBeRefreshedOrUsedToLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain := issueTestToken(t, client.Context(), &user, nil)

	client.WithToken(plain).PostJSON("/auth/refresh", nil).
		AssertUnprocessable().AssertInvalid("access_token")

	client.WithToken(plain).PostJSON("/auth/logout", nil).
		AssertUnprocessable().AssertInvalid("token")

	client.WithToken(plain).GetJSON("/auth/user").AssertOK()
}

func TestLogoutWithExpiringToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	expiry := apitokens.TokenExpiry(client.Context())
	plain := issueTestToken(t, client.Context(), &user, &expiry)

	client.WithToken(plain).PostJSON("/auth/logout", nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})

	client.WithToken(plain).GetJSON("/auth/user").AssertUnauthorized()
	client.PostJSON("/auth/logout", nil).AssertUnauthorized()
	client.PostJSON("/auth/refresh", nil).AssertUnauthorized()
}

func TestRepeatedFailedLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "test@example.com" })

	for range 4 {
		client.PostJSON("/auth/login", map[string]any{
			"email": "test@example.com", "password": "wrong-password",
		}).AssertUnprocessable().AssertInvalid("email")
	}

	// A successful login clears the failed-attempt counter.
	client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "password",
	}).AssertOK()

	for range 5 {
		client.PostJSON("/auth/login", map[string]any{
			"email": "test@example.com", "password": "wrong-password",
		}).AssertUnprocessable().AssertInvalid("email")
	}

	client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "wrong-password",
	}).AssertTooManyRequests()
}

func TestLastUsedAtIsOnlyRefreshedWhenStale(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	expiry := apitokens.TokenExpiry(client.Context())
	plain := issueTestToken(t, client.Context(), &user, &expiry)

	client.WithToken(plain).GetJSON("/auth/user").AssertOK()

	stored := func() time.Time {
		token, err := model.Query[models.ApiToken]().First(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		if token.LastUsedAt == nil {
			t.Fatal("last_used_at was not set")
		}

		return *token.LastUsedAt
	}

	_ = stored()

	token, err := model.Query[models.ApiToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stale := date.Now(client.Context()).Add(-time.Hour)
	if err := model.Update(client.Context(), &token, db.Values{"last_used_at": stale}); err != nil {
		t.Fatal(err)
	}

	client.WithToken(plain).GetJSON("/auth/user").AssertOK()

	refreshed := stored()
	if !refreshed.After(stale) {
		t.Fatalf("last_used_at = %v, want after stale %v", refreshed, stale)
	}

	client.WithToken(plain).GetJSON("/auth/user").AssertOK()

	if again := stored(); !again.Equal(refreshed) {
		t.Fatalf("last_used_at changed on a fresh request: %v != %v", again, refreshed)
	}
}

func issueTestToken(t *testing.T, ctx context.Context, user *models.User, expiresAt *time.Time) string {
	t.Helper()

	_, plainText, err := services.From(ctx).AccessTokens.Generate(ctx, user, "test", expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	return plainText
}
