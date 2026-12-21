package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/apitokens"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func strPtr(value string) *string { return &value }

func int64Ptr(value int64) *int64 { return &value }

func testDate(value string) *date.Date {
	parsed, err := date.Parse(value)
	if err != nil {
		panic(err)
	}

	return &parsed
}

func subjectInput() services.SubjectInput {
	return services.SubjectInput{
		FirstName: "Test",
		LastName:  strPtr("Subject"),
		Email:     strPtr("test@example.com"),
	}
}

func TestSubjectsServiceCreatesAndUpdates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)

	input := subjectInput()
	ownerPtr := &owner.ID
	input.UserID = &ownerPtr

	subject, err := services.From(ctx).Subjects.Upsert(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	client.AssertModelExists(&subject)

	if subject.UserID == nil || *subject.UserID != owner.ID {
		t.Fatalf("user_id = %v, want %s", subject.UserID, owner.ID)
	}

	input = subjectInput()
	input.ID = &subject.ID
	input.FirstName = "Updated"

	updated, err := services.From(ctx).Subjects.Upsert(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	if updated.ID != subject.ID || updated.FirstName != "Updated" {
		t.Fatalf("unexpected update: %+v", updated)
	}

	if updated.UserID == nil || *updated.UserID != owner.ID {
		t.Fatal("omitting user_id changed the owner")
	}

	client.AssertDatabaseCount("subjects", 1)
}

func TestSubjectsServiceSyncsNestedCollections(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	input := subjectInput()
	input.Highlights = []services.SubjectHighlightInput{
		{Content: "One"},
		{Content: "Two", Sort: int64Ptr(2)},
	}
	input.Skills = []services.SkillInput{
		{Name: "Go", Category: strPtr("Language")},
	}
	input.Employers = []services.EmployerInput{
		{
			Name: "Acme", City: strPtr("Test City"), State: strPtr("Test State"),
			StartedAt: testDate("2020-01-01"),
			Highlights: []services.EmployerHighlightInput{
				{Content: "Did things"},
			},
		},
	}
	input.Education = []services.EducationInput{
		{
			Name: "State University", MajorDegree: strPtr("Computer Science"), EarnedMajorDegree: true,
			StartedAt: testDate("2016-09-01"), EndedAt: testDate("2020-05-01"),
			Highlights: []services.EducationHighlightInput{
				{Content: "Studied things"},
			},
		},
	}

	subject, err := services.From(ctx).Subjects.Upsert(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("subject_highlights", 2)
	client.AssertDatabaseCount("skills", 1)
	client.AssertDatabaseCount("employers", 1)
	client.AssertDatabaseCount("employer_highlights", 1)
	client.AssertDatabaseCount("education", 1)
	client.AssertDatabaseCount("education_highlights", 1)

	highlights, err := model.Related[models.SubjectHighlight](&subject, "highlights").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}

	var kept models.SubjectHighlight

	for _, highlight := range highlights {
		if highlight.Content == "One" {
			kept = highlight
		}
	}

	if kept.Sort != 9999 {
		t.Fatalf("missing sort became %d, want 9999", kept.Sort)
	}

	if kept.SubjectID == nil || *kept.SubjectID != subject.ID {
		t.Fatal("highlight subject_id was not set")
	}

	update := subjectInput()
	update.ID = &subject.ID
	update.Highlights = []services.SubjectHighlightInput{
		{ID: &kept.ID, Content: "One (updated)", Sort: int64Ptr(1)},
	}
	update.Skills = []services.SkillInput{}
	update.Employers = []services.EmployerInput{}
	update.Education = []services.EducationInput{}

	if _, err := services.From(ctx).Subjects.Upsert(ctx, update); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("subject_highlights", 1)
	client.AssertDatabaseEmpty("skills")
	client.AssertDatabaseEmpty("employers")
	client.AssertDatabaseEmpty("employer_highlights")
	client.AssertDatabaseEmpty("education")
	client.AssertDatabaseEmpty("education_highlights")

	remaining, err := model.Find[models.SubjectHighlight](ctx, kept.ID)
	if err != nil {
		t.Fatal(err)
	}

	if remaining.Content != "One (updated)" || remaining.Sort != 1 {
		t.Fatalf("unexpected remaining highlight: %+v", remaining)
	}
}

func TestSubjectsServiceDeleteRemovesChildren(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject := client.Create(factories.Subject.
		Has(1, factories.SubjectHighlight, "highlights").
		Has(1, factories.Skill, "skills").
		Has(1, factories.Employer.Has(1, factories.EmployerHighlight, "highlights"), "employers").
		Has(1, factories.Education.Has(1, factories.EducationHighlight, "highlights"), "education"))

	if err := services.From(ctx).Subjects.Delete(ctx, &subject); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&subject)
	client.AssertDatabaseEmpty("subject_highlights")
	client.AssertDatabaseEmpty("skills")
	client.AssertDatabaseEmpty("employers")
	client.AssertDatabaseEmpty("employer_highlights")
	client.AssertDatabaseEmpty("education")
	client.AssertDatabaseEmpty("education_highlights")
}

func TestSubjectsServiceHighlightUpsertAndDelete(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject := client.Create(factories.Subject)

	highlight, err := services.From(ctx).Subjects.UpsertHighlight(ctx, services.SubjectHighlightInput{
		SubjectID: &subject.ID, Content: "Content",
	})
	if err != nil {
		t.Fatal(err)
	}

	if highlight.Sort != 9999 {
		t.Fatalf("sort = %d, want 9999", highlight.Sort)
	}

	highlight, err = services.From(ctx).Subjects.UpsertHighlight(ctx, services.SubjectHighlightInput{
		ID: &highlight.ID, SubjectID: &subject.ID, Content: "Updated", Sort: int64Ptr(3),
	})
	if err != nil {
		t.Fatal(err)
	}

	if highlight.Content != "Updated" || highlight.Sort != 3 {
		t.Fatalf("unexpected highlight: %+v", highlight)
	}

	client.AssertDatabaseCount("subject_highlights", 1)

	if err := services.From(ctx).Subjects.DeleteHighlight(ctx, &highlight); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&highlight)
}

func TestSkillsServiceUpsertAndDelete(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject := client.Create(factories.Subject)

	skill, err := services.From(ctx).Skills.Upsert(ctx, services.SkillInput{
		SubjectID: &subject.ID, Name: "Go", Category: strPtr("Language"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if skill.Sort != 9999 {
		t.Fatalf("sort = %d, want 9999", skill.Sort)
	}

	skill, err = services.From(ctx).Skills.Upsert(ctx, services.SkillInput{
		ID: &skill.ID, SubjectID: &subject.ID, Name: "Go (updated)", Category: strPtr("Language"), Sort: int64Ptr(7),
	})
	if err != nil {
		t.Fatal(err)
	}

	if skill.Name != "Go (updated)" {
		t.Fatalf("name = %q", skill.Name)
	}

	client.AssertDatabaseCount("skills", 1)

	if err := services.From(ctx).Skills.Delete(ctx, &skill); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&skill)
}

func TestEducationsServiceUpsertSyncsHighlights(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject := client.Create(factories.Subject)

	education, err := services.From(ctx).Educations.Upsert(ctx, services.EducationInput{
		SubjectID: &subject.ID, Name: "State University",
		City: strPtr("Test City"), State: strPtr("Test State"),
		MajorDegree: strPtr("Computer Science"), EarnedMajorDegree: true,
		StartedAt: testDate("2016-09-01"), EndedAt: testDate("2020-05-01"),
		Highlights: []services.EducationHighlightInput{{Content: "Studied"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if education.StartedAt == nil || education.StartedAt.String() != "2016-09-01" {
		t.Fatalf("started_at = %v", education.StartedAt)
	}

	if !education.EarnedMajorDegree {
		t.Fatal("earned_major_degree should be stored true")
	}

	client.AssertDatabaseCount("education_highlights", 1)

	updated, err := services.From(ctx).Educations.Upsert(ctx, services.EducationInput{
		ID: &education.ID, SubjectID: &subject.ID, Name: "State University",
		MajorDegree: strPtr("Computer Science"), EarnedMajorDegree: true,
		StartedAt: testDate("2016-09-01"), EndedAt: nil,
		Highlights: []services.EducationHighlightInput{},
	})
	if err != nil {
		t.Fatal(err)
	}

	if !updated.IsCurrent() {
		t.Fatal("education with no ended_at should be current")
	}

	client.AssertDatabaseEmpty("education_highlights")

	if err := services.From(ctx).Educations.Delete(ctx, &updated); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&updated)
}

func TestEmployersServiceUpsertAndDeleteWithHighlights(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject := client.Create(factories.Subject)

	employer, err := services.From(ctx).Employers.Upsert(ctx, services.EmployerInput{
		SubjectID: &subject.ID, Name: "Acme",
		City: strPtr("Test City"), State: strPtr("Test State"),
		StartedAt:  testDate("2020-01-01"),
		Highlights: []services.EmployerHighlightInput{{Content: "Did things", Sort: int64Ptr(1)}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if !employer.IsCurrent() {
		t.Fatal("employer with no ended_at should be current")
	}

	client.AssertDatabaseCount("employer_highlights", 1)

	if err := services.From(ctx).Employers.Delete(ctx, &employer); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&employer)
	client.AssertDatabaseEmpty("employer_highlights")
}

func TestUsersServiceUpsertHashesAndKeepsPassword(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	password := "password"

	user, err := services.From(ctx).Users.Upsert(ctx, services.UserInput{
		Email: "test@example.com", Role: models.RoleAdmin, Password: &password,
	})
	if err != nil {
		t.Fatal(err)
	}

	if user.Role != models.RoleAdmin {
		t.Fatalf("role = %s", user.Role)
	}

	if hash.Check("wrong-password", user.Password) {
		t.Fatal("wrong password matched")
	}

	if !hash.Check("password", user.Password) {
		t.Fatal("password did not match its hash")
	}

	updated, err := services.From(ctx).Users.Upsert(ctx, services.UserInput{
		ID: &user.ID, Email: "new@example.com", Role: models.RoleBasic,
	})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Email != "new@example.com" || updated.Role != models.RoleBasic {
		t.Fatalf("unexpected update: %+v", updated)
	}

	if !hash.Check("password", updated.Password) {
		t.Fatal("omitting the password changed the hash")
	}
}

func TestUsersServiceDeleteRemovesTokensFirst(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	token, _, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "test", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := services.From(ctx).Users.Delete(ctx, &user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&user)
	client.AssertModelMissing(&token)
}

func TestAccessTokensServiceGeneratesAndRefreshes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	expiry := apitokens.TokenExpiry(ctx)

	token, plainText, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "login-token", &expiry)
	if err != nil {
		t.Fatal(err)
	}

	if token.TokenableID != user.ID || token.Name != "login-token" {
		t.Fatalf("unexpected token: %+v", token)
	}

	if token.ExpiresAt == nil || expiry.Sub(*token.ExpiresAt).Abs() > time.Second {
		t.Fatalf("stored expiry %v differs from %v", token.ExpiresAt, expiry)
	}

	refreshed, refreshedPlain, err := services.From(ctx).AccessTokens.Refresh(ctx, &token)
	if err != nil {
		t.Fatal(err)
	}

	if refreshed == nil {
		t.Fatal("an unexpired token should refresh")
	}

	if refreshed.ID == token.ID || refreshed.Name != "login-token" || refreshedPlain == plainText {
		t.Fatalf("unexpected refreshed token: %+v", refreshed)
	}

	expired, err := model.Find[models.ApiToken](ctx, token.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !expired.IsExpired(ctx) {
		t.Fatal("refresh should expire the old token")
	}
}

func TestAccessTokensServicePruneAndRefreshGuards(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	now := date.Now(ctx)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	expired, _, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "expired", &past)
	if err != nil {
		t.Fatal(err)
	}

	unexpired, _, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "unexpired", &future)
	if err != nil {
		t.Fatal(err)
	}

	neverExpires, _, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "never", nil)
	if err != nil {
		t.Fatal(err)
	}

	deleted, err := services.From(ctx).AccessTokens.PruneExpired(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if deleted != 1 {
		t.Fatalf("pruned %d, want 1", deleted)
	}

	client.AssertModelMissing(&expired)
	client.AssertModelExists(&unexpired)
	client.AssertModelExists(&neverExpires)

	refreshed, _, err := services.From(ctx).AccessTokens.Refresh(ctx, &neverExpires)
	if err != nil {
		t.Fatal(err)
	}

	if refreshed != nil {
		t.Fatal("a never-expiring token should not refresh")
	}

	client.AssertModelExists(&neverExpires)

	token, _, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "test", &future)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Update(ctx, &token, db.Values{"expires_at": past}); err != nil {
		t.Fatal(err)
	}

	refreshed, _, err = services.From(ctx).AccessTokens.Refresh(ctx, &token)
	if err != nil {
		t.Fatal(err)
	}

	if refreshed != nil {
		t.Fatal("an expired token should not refresh")
	}

	if err := services.From(ctx).AccessTokens.Delete(ctx, &token); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&token)
}
