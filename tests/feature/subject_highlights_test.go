package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func TestSubjectHighlightsArePaginated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(5, factories.SubjectHighlight, "highlights"), "subjects"))
	subject := client.Create(factories.Subject.Has(15, factories.SubjectHighlight, "highlights"))
	basicSubject := basic.Subjects[0]

	body := client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/highlights?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.HighlightData]]()
	if body.TotalItems != 15 || body.TotalPages != 2 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected page: %+v", body)
	}

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/highlights").AssertForbidden()

	body = client.ActingAs(&basic).GetJSON("/subjects/" + basicSubject.ID.String() + "/highlights?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.HighlightData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 {
		t.Fatalf("unexpected basic page: %+v", body)
	}
}

func TestSubjectHighlightCRUDAndVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(1, factories.SubjectHighlight, "highlights"), "subjects"))
	subject := client.Create(factories.Subject.Has(1, factories.SubjectHighlight, "highlights"))
	basicSubject := basic.Subjects[0]

	highlights, err := model.Related[models.SubjectHighlight](&subject, "highlights").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	highlight := highlights[0]

	basicHighlights, err := model.Related[models.SubjectHighlight](&basicSubject, "highlights").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicHighlight := basicHighlights[0]

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/highlights/" + highlight.ID.String()).AssertOK().
		AssertJSON(map[string]any{"id": highlight.ID.String(), "content": highlight.Content, "sort": highlight.Sort})

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/highlights/" + highlight.ID.String()).AssertForbidden()

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/highlights", map[string]any{"content": "Test"}).AssertForbidden()

	client.ActingAs(&admin).PostJSON("/subjects/"+subject.ID.String()+"/highlights", map[string]any{"content": "Test"}).AssertCreated().
		AssertJSON(map[string]any{"content": "Test", "sort": 9999})

	client.ActingAs(&basic).PostJSON("/subjects/"+basicSubject.ID.String()+"/highlights", map[string]any{"content": "Test"}).AssertCreated()

	client.ActingAs(&admin).PutJSON("/subjects/"+subject.ID.String()+"/highlights/"+highlight.ID.String(),
		map[string]any{"content": "Test", "sort": 1}).AssertOK().
		AssertJSON(map[string]any{"id": highlight.ID.String(), "content": "Test", "sort": 1})

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/highlights/"+highlight.ID.String(),
		map[string]any{"content": "Test", "sort": 1}).AssertForbidden()

	client.ActingAs(&basic).PatchJSON("/subjects/"+basicSubject.ID.String()+"/highlights/"+basicHighlight.ID.String(),
		map[string]any{"content": "Test", "sort": 1}).AssertOK()

	client.ActingAs(&admin).DeleteJSON("/subjects/"+subject.ID.String()+"/highlights/"+highlight.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&highlight)

	client.ActingAs(&basic).DeleteJSON("/subjects/"+basicSubject.ID.String()+"/highlights/"+basicHighlight.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&basicHighlight)
}

func TestPartialSubjectHighlightUpdateKeepsSort(t *testing.T) {
	client := tests.New(t)
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.For(basic, "user"))
	highlight := client.Create(factories.SubjectHighlight.For(subject, "subject"))

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/highlights/"+highlight.ID.String(), map[string]any{
		"content": "Rewritten",
	}).AssertOK().AssertJSON(map[string]any{
		"id": highlight.ID.String(), "content": "Rewritten", "sort": highlight.Sort,
	})
}
