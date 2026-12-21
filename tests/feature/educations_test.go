package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func educationPayload() map[string]any {
	return map[string]any{
		"name": "Test", "city": "Test City", "state": "Test State",
		"major_degree": "Test Major", "earned_major_degree": true,
		"minor_degree": "Test Minor", "earned_minor_degree": true,
		"started_at": "2020-01-01", "ended_at": "2020-02-01",
	}
}

func TestEducationsArePaginated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(5, factories.Education, "education"), "subjects"))
	subject := client.Create(factories.Subject.Has(15, factories.Education, "education"))
	basicSubject := basic.Subjects[0]

	body := client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/educations?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.EducationData]]()
	if body.TotalItems != 15 || body.TotalPages != 2 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected page: %+v", body)
	}

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/educations").AssertForbidden()

	body = client.ActingAs(&basic).GetJSON("/subjects/" + basicSubject.ID.String() + "/educations?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.EducationData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 {
		t.Fatalf("unexpected basic page: %+v", body)
	}
}

func TestEducationCRUDAndVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(1, factories.Education, "education"), "subjects"))
	subject := client.Create(factories.Subject.Has(1, factories.Education, "education"))
	basicSubject := basic.Subjects[0]

	rows, err := model.Related[models.Education](&subject, "education").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	education := rows[0]

	basicRows, err := model.Related[models.Education](&basicSubject, "education").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicEducation := basicRows[0]

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/educations/" + education.ID.String()).AssertOK().
		AssertJSON(map[string]any{"id": education.ID.String(), "name": education.Name, "is_current": education.IsCurrent()})

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/educations/" + education.ID.String()).AssertForbidden()

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/educations", educationPayload()).AssertForbidden()

	expected := map[string]any{
		"name": "Test", "city": "Test City", "state": "Test State",
		"major_degree": "Test Major", "earned_major_degree": true,
		"minor_degree": "Test Minor", "earned_minor_degree": true,
		"started_at": "2020-01-01T00:00:00+00:00", "ended_at": "2020-02-01T00:00:00+00:00", "is_current": false,
	}

	client.ActingAs(&admin).PostJSON("/subjects/"+subject.ID.String()+"/educations", educationPayload()).AssertCreated().
		AssertJSON(expected)

	client.ActingAs(&basic).PostJSON("/subjects/"+basicSubject.ID.String()+"/educations", educationPayload()).AssertCreated()

	client.ActingAs(&admin).PutJSON("/subjects/"+subject.ID.String()+"/educations/"+education.ID.String(), educationPayload()).AssertOK().
		AssertJSON(expected)

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/educations/"+education.ID.String(), educationPayload()).AssertForbidden()
	client.ActingAs(&basic).PatchJSON("/subjects/"+basicSubject.ID.String()+"/educations/"+basicEducation.ID.String(), educationPayload()).AssertOK()

	client.ActingAs(&admin).DeleteJSON("/subjects/"+subject.ID.String()+"/educations/"+education.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&education)

	client.ActingAs(&basic).DeleteJSON("/subjects/"+basicSubject.ID.String()+"/educations/"+basicEducation.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&basicEducation)
}
