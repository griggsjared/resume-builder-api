package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apidata"
	"app/models"
	"app/tests"
)

func TestSkillsArePaginatedForASubject(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(5, factories.Skill, "skills"), "subjects"))
	subject := client.Create(factories.Subject.Has(15, factories.Skill, "skills"))
	basicSubject := basic.Subjects[0]

	body := client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/skills?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.SkillData]]()
	if body.TotalItems != 15 || body.TotalPages != 2 || body.PreviousPageURL != nil || len(body.Items) != 10 {
		t.Fatalf("unexpected page: %+v", body)
	}

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/skills").AssertForbidden()

	body = client.ActingAs(&basic).GetJSON("/subjects/" + basicSubject.ID.String() + "/skills?page=1&per_page=10").AssertOK().
		JSON[apidata.Paginated[apidata.SkillData]]()
	if body.TotalItems != 5 || body.TotalPages != 1 {
		t.Fatalf("unexpected basic page: %+v", body)
	}
}

func TestSkillCRUDAndVisibility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic).
		Has(1, factories.Subject.Has(1, factories.Skill, "skills"), "subjects"))
	subject := client.Create(factories.Subject.Has(1, factories.Skill, "skills"))
	basicSubject := basic.Subjects[0]

	skills, err := model.Related[models.Skill](&subject, "skills").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	skill := skills[0]

	basicSkills, err := model.Related[models.Skill](&basicSubject, "skills").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	basicSkill := basicSkills[0]
	payload := map[string]any{"name": "Test", "category": "Test Category", "sort": 1}

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/skills/" + skill.ID.String()).AssertOK().
		AssertJSON(map[string]any{"id": skill.ID.String(), "name": skill.Name, "category": skill.Category, "sort": skill.Sort})

	client.ActingAs(&basic).GetJSON("/subjects/" + subject.ID.String() + "/skills/" + skill.ID.String()).AssertForbidden()

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/skills", payload).AssertForbidden()

	client.ActingAs(&admin).PostJSON("/subjects/"+subject.ID.String()+"/skills", payload).AssertCreated().
		AssertJSON(map[string]any{"name": "Test", "category": "Test Category", "sort": 1})

	client.ActingAs(&basic).PostJSON("/subjects/"+basicSubject.ID.String()+"/skills", payload).AssertCreated()

	client.ActingAs(&admin).PutJSON("/subjects/"+subject.ID.String()+"/skills/"+skill.ID.String(), payload).AssertOK().
		AssertJSON(map[string]any{"id": skill.ID.String(), "name": "Test", "category": "Test Category", "sort": 1})

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/skills/"+skill.ID.String(), payload).AssertForbidden()
	client.ActingAs(&basic).PatchJSON("/subjects/"+basicSubject.ID.String()+"/skills/"+basicSkill.ID.String(), payload).AssertOK()

	client.ActingAs(&admin).DeleteJSON("/subjects/"+subject.ID.String()+"/skills/"+skill.ID.String(), nil).AssertOK().
		AssertJSON(map[string]string{"message": "Ok"})
	client.AssertModelMissing(&skill)

	client.ActingAs(&basic).DeleteJSON("/subjects/"+basicSubject.ID.String()+"/skills/"+basicSkill.ID.String(), nil).AssertOK()
	client.AssertModelMissing(&basicSkill)
}

func TestPartialSkillUpdateKeepsOmittedFields(t *testing.T) {
	client := tests.New(t)
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.For(basic, "user"))
	skill := client.Create(factories.Skill.For(subject, "subject"))

	client.ActingAs(&basic).PatchJSON("/subjects/"+subject.ID.String()+"/skills/"+skill.ID.String(), map[string]any{
		"name": "Renamed",
	}).AssertOK().AssertJSON(map[string]any{
		"id": skill.ID.String(), "name": "Renamed", "category": skill.Category, "sort": skill.Sort,
	})
}

func TestSkillValidationAndForeignSkillNotFound(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	basic := client.Create(factories.User.State(factories.Basic))
	subject := client.Create(factories.Subject.For(basic, "user"))
	foreignSubject := client.Create(factories.Subject.Has(1, factories.Skill, "skills"))

	foreignSkills, err := model.Related[models.Skill](&foreignSubject, "skills").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).GetJSON("/subjects/" + subject.ID.String() + "/skills/" + foreignSkills[0].ID.String()).AssertNotFound()

	client.ActingAs(&basic).PostJSON("/subjects/"+subject.ID.String()+"/skills", map[string]any{"sort": 10000}).
		AssertUnprocessable().AssertInvalid("name", "sort")
}
