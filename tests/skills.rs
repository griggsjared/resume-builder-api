use app::models::{Skill, Subject, User};
use laravel::testing::prelude::*;

async fn setup() -> laravel::Result<(User, User, Subject, Subject)> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::skills, Skill::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::skills, Skill::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();

    Ok((admin, basic, subject, basic_subject))
}

#[laravel::test]
async fn skills_are_paginated_for_a_subject(app: Application) -> laravel::Result<()> {
    let (admin, basic, subject, basic_subject) = setup().await?;

    app.get(format!("/subjects/{}/skills?page=1&per_page=10", subject.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "total_items": 15,
            "total_pages": 2,
            "previous_page_url": null,
        }))
        .assert_json_structure(json!({
            "next_page_url": [],
            "items": { "*": ["id", "name", "category", "sort"] },
        }));

    app.get(format!("/subjects/{}/skills?page=1&per_page=10", subject.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/subjects/{}/skills?page=1&per_page=10", basic_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 5, "total_pages": 1 }));

    Ok(())
}

#[laravel::test]
async fn a_skill_can_be_shown_created_updated_and_deleted(app: Application) -> laravel::Result<()> {
    let (admin, basic, subject, basic_subject) = setup().await?;
    let skill = subject.skills().first().await?.expect("subject has skills");
    let basic_skill = basic_subject.skills().first().await?.expect("basic subject has skills");

    app.get(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": skill.id,
            "name": skill.name,
            "category": skill.category,
            "sort": skill.sort,
        }));

    app.get(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/skills", subject.id))
        .acting_as(&basic)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/skills", subject.id))
        .acting_as(&admin)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_created()
        .assert_json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .assert_json_structure(json!({ "id": [] }));

    app.post(format!("/subjects/{}/skills", basic_subject.id))
        .acting_as(&basic)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_created();

    app.put(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&admin)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_ok()
        .assert_json(json!({ "id": skill.id, "name": "Test", "category": "Test Category", "sort": 1 }));

    app.patch(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&basic)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_forbidden();

    app.patch(format!("/subjects/{}/skills/{}", basic_subject.id, basic_skill.id))
        .acting_as(&basic)
        .json(json!({ "name": "Test", "category": "Test Category", "sort": 1 }))
        .await
        .assert_ok();

    app.delete(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&skill).await;

    app.delete(format!("/subjects/{}/skills/{}", basic_subject.id, basic_skill.id))
        .acting_as(&basic)
        .await
        .assert_ok();

    app.assert_model_missing(&basic_skill).await;

    Ok(())
}

#[laravel::test]
async fn a_partial_skill_update_keeps_omitted_fields(app: Application) -> laravel::Result<()> {
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().for_(Subject::user, &basic).create().await?;
    let skill = Skill::factory().for_(Skill::subject, &subject).create().await?;

    app.patch(format!("/subjects/{}/skills/{}", subject.id, skill.id))
        .acting_as(&basic)
        .json(json!({ "name": "Renamed" }))
        .await
        .assert_ok()
        .assert_json(json!({
            "id": skill.id,
            "name": "Renamed",
            "category": skill.category,
            "sort": skill.sort,
        }));

    Ok(())
}

#[laravel::test]
async fn a_skill_needs_a_name_and_a_sort_in_range(app: Application) -> laravel::Result<()> {
    let (_admin, basic, _subject, basic_subject) = setup().await?;

    app.post(format!("/subjects/{}/skills", basic_subject.id))
        .acting_as(&basic)
        .json(json!({ "sort": 10000 }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["name", "sort"]);

    Ok(())
}

#[laravel::test]
async fn a_skill_belonging_to_another_subject_is_not_found(app: Application) -> laravel::Result<()> {
    let (admin, _basic, subject, basic_subject) = setup().await?;
    let foreign_skill = basic_subject.skills().first().await?.expect("basic subject has skills");

    app.get(format!("/subjects/{}/skills/{}", subject.id, foreign_skill.id))
        .acting_as(&admin)
        .await
        .assert_not_found();

    Ok(())
}
