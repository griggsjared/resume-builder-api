package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/services"
	"app/tests"
)

func TestUsersArePaginatedAndScopedToCaller(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	client.CreateMany(38, factories.User)

	body := client.ActingAs(&admin).GetJSON("/users?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.UserData]]()
	if body.TotalItems != 40 || body.TotalPages != 4 || body.PreviousPageURL != nil || body.NextPageURL == nil || len(body.Items) != 10 {
		t.Fatalf("unexpected admin page: %+v", body)
	}

	body = client.ActingAs(&basic).GetJSON("/users?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.UserData]]()
	if body.TotalItems != 1 || body.TotalPages != 1 || body.PreviousPageURL != nil || body.NextPageURL != nil {
		t.Fatalf("unexpected basic page: %+v", body)
	}

	client.GetJSON("/users").AssertUnauthorized()
}

func TestUsersCanBeSearchedAndFilteredByRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.User.State(factories.Basic), func(u *models.User) { u.Email = "findme-z@example.com" })
	client.Create(factories.User.State(factories.Admin), func(u *models.User) { u.Email = "findme-a@example.com" })

	body := client.ActingAs(&admin).GetJSON("/users?search=findme&order_by=email&order=asc").AssertOK().
		JSON[apidata.Paginated[apidata.UserData]]()
	if body.TotalItems != 2 || body.Items[0].Email != "findme-a@example.com" || body.Items[1].Email != "findme-z@example.com" {
		t.Fatalf("unexpected search results: %+v", body.Items)
	}

	body = client.ActingAs(&admin).GetJSON("/users?role=admin").AssertOK().
		JSON[apidata.Paginated[apidata.UserData]]()
	if body.TotalItems != 2 {
		t.Fatalf("role filter total = %d, want 2", body.TotalItems)
	}
}

func TestUserShowVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	target := client.Create(factories.User.State(factories.Basic))

	client.ActingAs(&admin).GetJSON("/users/" + target.ID.String()).AssertOK().AssertJSON(map[string]any{
		"id":    target.ID.String(),
		"email": target.Email,
		"role":  map[string]any{"value": "basic", "label": "Basic"},
	})

	client.ActingAs(&basic).GetJSON("/users/" + target.ID.String()).AssertForbidden()
	client.ActingAs(&basic).GetJSON("/users/" + basic.ID.String()).AssertOK()
}

func TestAdminCanCreateUserWithAnyRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"email": "test@example.com", "password": "password", "role": "admin",
	}).AssertCreated().AssertJSON(map[string]any{
		"email": "test@example.com",
		"role":  map[string]any{"value": "admin", "label": "Admin"},
	})

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com", "role": "admin"})

	client.ActingAs(&basic).PostJSON("/users", map[string]any{
		"email": "other@example.com", "password": "password", "role": "admin",
	}).AssertForbidden()

	client.AssertDatabaseMissing("users", db.Values{"email": "other@example.com"})
}

func TestCreateUserValidation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"email": "not-an-email", "password": "password", "role": "root",
	}).AssertUnprocessable().AssertInvalid("email", "role")
}

func TestUserUpdateVisibilityAndRoleHandling(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	target := client.Create(factories.User.State(factories.Basic))

	client.ActingAs(&admin).PatchJSON("/users/"+target.ID.String(), map[string]any{
		"email": "test@example.com", "password": "password", "role": "admin",
	}).AssertOK().AssertJSON(map[string]any{
		"id":    target.ID.String(),
		"email": "test@example.com",
		"role":  map[string]any{"value": "admin", "label": "Admin"},
	})

	client.ActingAs(&basic).PatchJSON("/users/"+target.ID.String(), map[string]any{
		"email": "taken@example.com", "password": "password", "role": "admin",
	}).AssertForbidden()

	// A basic user editing themselves cannot change their role.
	client.ActingAs(&basic).PatchJSON("/users/"+basic.ID.String(), map[string]any{
		"email": "newemail@example.com", "password": "password", "role": "admin",
	}).AssertOK().AssertJSON(map[string]any{
		"id":    basic.ID.String(),
		"email": "newemail@example.com",
		"role":  map[string]any{"value": "basic", "label": "Basic"},
	})
}

func TestUserDeleteRules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	target := client.Create(factories.User.State(factories.Basic))

	token, _, err := services.From(client.Context()).AccessTokens.Generate(client.Context(), &target, "test", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).DeleteJSON("/users/"+target.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})

	client.AssertModelMissing(&target)
	client.AssertModelMissing(&token)

	client.ActingAs(&basic).DeleteJSON("/users/"+basic.ID.String(), nil).AssertForbidden()
	client.ActingAs(&admin).DeleteJSON("/users/"+admin.ID.String(), nil).AssertForbidden()

	client.AssertModelExists(&basic)
	client.AssertModelExists(&admin)
}

func TestUserPasswordMinimumLength(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"email": "test@example.com", "password": "short",
	}).AssertUnprocessable().AssertInvalid("password")

	client.ActingAs(&admin).PatchJSON("/users/"+admin.ID.String(), map[string]any{
		"email": admin.Email, "password": "short",
	}).AssertUnprocessable().AssertInvalid("password")
}

func TestChangingPasswordRevokesOtherTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Basic), func(u *models.User) { u.Email = "test@example.com" })

	body := client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "password",
	}).AssertOK().JSON[tokenResponse]()
	current := body.AccessToken

	_, otherPlain, err := services.From(client.Context()).AccessTokens.Generate(client.Context(), &user, "other-device", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(current).PatchJSON("/users/"+user.ID.String(), map[string]any{
		"email": "test@example.com", "password": "new-password",
	}).AssertOK()

	client.WithToken(current).GetJSON("/auth/user").AssertOK()
	client.WithToken(otherPlain).GetJSON("/auth/user").AssertUnauthorized()

	client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "password",
	}).AssertUnprocessable()

	client.PostJSON("/auth/login", map[string]any{
		"email": "test@example.com", "password": "new-password",
	}).AssertOK()
}
