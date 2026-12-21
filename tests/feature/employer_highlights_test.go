package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func TestEmployerHighlightsArePaginated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.
			Has(1, factories.Employer.Has(5, factories.EmployerHighlight, "highlights"), "employers"), "subjects"))
	subject := client.Create(factories.Subject.
		Has(1, factories.Employer.Has(15, factories.EmployerHighlight, "highlights"), "employers"))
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

	body := client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/employers/" + employer.ID.String() + "/highlights?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.HighlightData]]()
	if body.TotalItems != 15 || body.TotalPages != 2 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected page: %+v", body)
	}

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/employers/" + employer.ID.String() + "/highlights").AssertForbidden()

	body = client.ActingAs(&basic).GetJSON("/subjects/" + basicSubject.ID.String() + "/employers/" + basicEmployers[0].ID.String() + "/highlights").AssertOK().
		JSON[apidata.Paginated[apidata.HighlightData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 {
		t.Fatalf("unexpected basic page: %+v", body)
	}
}

func TestEmployerHighlightCRUDAndVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.
			Has(1, factories.Employer.Has(1, factories.EmployerHighlight, "highlights"), "employers"), "subjects"))
	subject := client.Create(factories.Subject.
		Has(1, factories.Employer.Has(1, factories.EmployerHighlight, "highlights"), "employers"))
	basicSubject := basic.Subjects[0]

	employers, err := model.Related[models.Employer](&subject, "employers").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicEmployers, err := model.Related[models.Employer](&basicSubject, "employers").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	employer := employers[0]
	basicEmployer := basicEmployers[0]

	highlights, err := model.Related[models.EmployerHighlight](&employer, "highlights").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicHighlights, err := model.Related[models.EmployerHighlight](&basicEmployer, "highlights").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	highlight := highlights[0]
	basicHighlight := basicHighlights[0]
	base := "/subjects/" + subject.ID.String() + "/employers/" + employer.ID.String() + "/highlights"
	basicBase := "/subjects/" + basicSubject.ID.String() + "/employers/" + basicEmployer.ID.String() + "/highlights"

	client.ActingAs(&admin).GetJSON(base + "/" + highlight.ID.String()).AssertOK().
		AssertJSON(map[string]any{"id": highlight.ID.String(), "content": highlight.Content, "sort": highlight.Sort})

	client.ActingAs(&basic).GetJSON(base + "/" + highlight.ID.String()).AssertForbidden()

	client.ActingAs(&basic).PostJSON(base, map[string]any{"content": "Test"}).AssertForbidden()

	client.ActingAs(&admin).PostJSON(base, map[string]any{"content": "Test"}).AssertCreated().
		AssertJSON(map[string]any{"content": "Test", "sort": 9999})

	client.ActingAs(&basic).PostJSON(basicBase, map[string]any{"content": "Test"}).AssertCreated()

	client.ActingAs(&admin).PutJSON(base+"/"+highlight.ID.String(), map[string]any{"content": "Test", "sort": 1}).AssertOK().
		AssertJSON(map[string]any{"id": highlight.ID.String(), "content": "Test", "sort": 1})

	client.ActingAs(&basic).PatchJSON(base+"/"+highlight.ID.String(), map[string]any{"content": "Test", "sort": 1}).AssertForbidden()
	client.ActingAs(&basic).PatchJSON(basicBase+"/"+basicHighlight.ID.String(), map[string]any{"content": "Test", "sort": 1}).AssertOK()

	client.ActingAs(&admin).DeleteJSON(base+"/"+highlight.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&highlight)

	client.ActingAs(&basic).DeleteJSON(basicBase+"/"+basicHighlight.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&basicHighlight)
}
