package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func subjectPayload() map[string]any {
	return map[string]any{
		"first_name":   "Test",
		"last_name":    "Subject",
		"title":        "Test Title",
		"city":         "Test City",
		"state":        "Test State",
		"phone_number": "555-555-5555",
		"email":        "test@example.com",
		"overview":     "Test Overview",
	}
}

func TestSubjectsArePaginatedAndScopedToCaller(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).Has(5, factories.Subject, "subjects"))
	client.CreateMany(40, factories.Subject)

	body := client.ActingAs(&admin).GetJSON("/subjects?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.SubjectData]]()
	if body.TotalItems != 45 || body.TotalPages != 5 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected admin page: %+v", body)
	}

	body = client.ActingAs(&basic).GetJSON("/subjects?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.SubjectData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 || body.PreviousPageURL != nil || body.NextPageURL != nil {
		t.Fatalf("unexpected basic page: %+v", body)
	}

	client.GetJSON("/subjects").AssertUnauthorized()
}

func TestSubjectsCanBeSearchedAndOrdered(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.Create(factories.Subject, func(s *models.Subject) {
		s.FirstName = "Zelda"
		s.LastName = new("Zephyr")
		s.Email = new("order-test-z@example.com")
	})
	client.Create(factories.Subject, func(s *models.Subject) {
		s.FirstName = "Amy"
		s.LastName = new("Yellow")
		s.Email = new("order-test-a@example.com")
	})

	body := client.ActingAs(&admin).GetJSON("/subjects?search=order-test&order_by=last_name&order=desc").AssertOK().
		JSON[apidata.Paginated[apidata.SubjectData]]()
	if body.TotalItems != 2 || *body.Items[0].LastName != "Zephyr" || *body.Items[1].LastName != "Yellow" {
		t.Fatalf("unexpected ordering: %+v", body.Items)
	}
}

func TestSubjectShowVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject)
	own := client.Create(factories.Subject.For(basic, "user"))

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String()).AssertOK().AssertJSON(map[string]any{
		"id":         subject.ID.String(),
		"first_name": subject.FirstName,
		"last_name":  subject.LastName,
		"title":      subject.Title,
		"city":       subject.City,
		"state":      subject.State,
		"overview":   subject.Overview,
	})

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String()).AssertForbidden()
	client.ActingAs(&basic).GetJSON("/subjects/" + own.ID.String()).AssertOK()
}

func TestSubjectCreateValidationAndAssignUser(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))

	client.ActingAs(&admin).PostJSON("/subjects", subjectPayload()).AssertCreated().AssertJSON(map[string]any{
		"first_name": "Test", "last_name": "Subject", "overview": "Test Overview",
	})

	client.ActingAs(&basic).PostJSON("/subjects", subjectPayload()).AssertCreated()

	client.ActingAs(&basic).PostJSON("/subjects", map[string]any{
		"last_name": "Subject", "email": "not-an-email",
	}).AssertUnprocessable().AssertInvalid("first_name", "email")

	payload := subjectPayload()
	payload["user"] = basic.ID.String()
	client.ActingAs(&admin).PostJSON("/subjects", payload).AssertCreated()
	client.AssertDatabaseHas("subjects", db.Values{"user_id": basic.ID})
}

func TestSubjectUpdateAndDeleteVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.
		Has(2, factories.SubjectHighlight, "highlights").
		Has(2, factories.Skill, "skills"))
	own := client.Create(factories.Subject.For(basic, "user"))

	client.ActingAs(&admin).PutJSON("/subjects/"+subject.ID.String(), subjectPayload()).AssertOK().
		AssertJSON(map[string]any{"id": subject.ID.String(), "first_name": "Test", "last_name": "Subject"})

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String(), subjectPayload()).AssertForbidden()

	client.ActingAs(&basic).PatchJSON("/subjects/"+own.ID.String(), subjectPayload()).AssertOK().
		AssertJSON(map[string]any{"id": own.ID.String(), "first_name": "Test"})

	client.ActingAs(&basic).DeleteJSON("/subjects/"+subject.ID.String(), nil).AssertForbidden()
	client.AssertModelExists(&subject)

	client.ActingAs(&admin).DeleteJSON("/subjects/"+subject.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&subject)
	client.AssertDatabaseEmpty("skills")
	client.AssertDatabaseEmpty("subject_highlights")

	client.ActingAs(&basic).DeleteJSON("/subjects/"+own.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&own)
}

func TestPartialSubjectUpdateKeepsOmittedFields(t *testing.T) {
	client := tests.New(t)
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.For(basic, "user"))

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String(), map[string]any{
		"first_name": "Renamed",
	}).AssertOK().AssertJSON(map[string]any{
		"id":           subject.ID.String(),
		"first_name":   "Renamed",
		"last_name":    subject.LastName,
		"title":        subject.Title,
		"city":         subject.City,
		"state":        subject.State,
		"phone_number": subject.PhoneNumber,
		"email":        subject.Email,
		"overview":     subject.Overview,
	})
}
