package feature_test

import (
	"testing"

	"go.laravel.com/date"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func employerPayload() map[string]any {
	return map[string]any{
		"name": "Test", "city": "Test City", "state": "Test State",
		"started_at": "2020-01-01", "ended_at": "2020-02-01",
	}
}

func dateValue(value *date.Date) any {
	if value == nil {
		return nil
	}

	return value.String() + "T00:00:00+00:00"
}

func TestEmployersArePaginated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(5, factories.Employer, "employers"), "subjects"))
	subject := client.Create(factories.Subject.Has(15, factories.Employer, "employers"))
	basicSubject := basic.Subjects[0]

	body := client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/employers?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.EmployerData]]()
	if body.TotalItems != 15 || body.TotalPages != 2 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected page: %+v", body)
	}

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/employers").AssertForbidden()

	body = client.ActingAs(&basic).GetJSON("/subjects/" + basicSubject.ID.String() + "/employers?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.EmployerData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 {
		t.Fatalf("unexpected basic page: %+v", body)
	}
}

func TestEmployerCRUDAndVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(1, factories.Employer, "employers"), "subjects"))
	subject := client.Create(factories.Subject.Has(1, factories.Employer, "employers"))
	basicSubject := basic.Subjects[0]

	employers, err := model.Related[models.Employer](&subject, "employers").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	employer := employers[0]

	basicEmployers, err := model.Related[models.Employer](&basicSubject, "employers").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicEmployer := basicEmployers[0]

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/employers/" + employer.ID.String()).AssertOK().
		AssertJSON(map[string]any{
			"id": employer.ID.String(), "name": employer.Name, "city": employer.City, "state": employer.State,
			"started_at": dateValue(employer.StartedAt), "ended_at": dateValue(employer.EndedAt),
			"is_current": employer.IsCurrent(),
		})

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/employers/" + employer.ID.String()).AssertForbidden()

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/employers", employerPayload()).AssertForbidden()

	client.ActingAs(&admin).PostJSON("/subjects/"+subject.ID.String()+"/employers", employerPayload()).AssertCreated().
		AssertJSON(map[string]any{
			"name": "Test", "city": "Test City", "state": "Test State",
			"started_at": "2020-01-01T00:00:00+00:00", "ended_at": "2020-02-01T00:00:00+00:00", "is_current": false,
		})

	client.ActingAs(&basic).PostJSON("/subjects/"+basicSubject.ID.String()+"/employers", employerPayload()).AssertCreated()

	client.ActingAs(&admin).PutJSON("/subjects/"+subject.ID.String()+"/employers/"+employer.ID.String(), employerPayload()).AssertOK().
		AssertJSON(map[string]any{"id": employer.ID.String(), "name": "Test", "started_at": "2020-01-01T00:00:00+00:00", "is_current": false})

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/employers/"+employer.ID.String(), employerPayload()).AssertForbidden()
	client.ActingAs(&basic).PatchJSON("/subjects/"+basicSubject.ID.String()+"/employers/"+basicEmployer.ID.String(), employerPayload()).AssertOK()

	client.ActingAs(&admin).DeleteJSON("/subjects/"+subject.ID.String()+"/employers/"+employer.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&employer)

	client.ActingAs(&basic).DeleteJSON("/subjects/"+basicSubject.ID.String()+"/employers/"+basicEmployer.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&basicEmployer)
}

func TestEmployerValidation(t *testing.T) {
	client := tests.New(t)
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.For(basic, "user"))

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/employers", map[string]any{
		"name": "Test", "started_at": "2020-02-01", "ended_at": "2020-01-01",
	}).AssertUnprocessable().AssertInvalid("city", "state", "ended_at")
}
