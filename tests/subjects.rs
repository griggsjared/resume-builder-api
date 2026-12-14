use app::models::{Skill, Subject, SubjectHighlight, User};
use laravel::testing::prelude::*;

fn subject_payload() -> serde_json::Value {
    json!({
        "first_name": "Test",
        "last_name": "Subject",
        "title": "Test Title",
        "city": "Test City",
        "state": "Test State",
        "phone_number": "555-555-5555",
        "email": "test@example.com",
        "overview": "Test Overview",
    })
}

#[laravel::test]
async fn subjects_are_paginated_and_scoped_to_the_caller(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(User::subjects, Subject::factory().count(5))
        .create()
        .await?;
    Subject::factory().count(40).create().await?;

    app.get("/subjects?page=1&per_page=10")
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "total_items": 45,
            "total_pages": 5,
            "previous_page_url": null,
        }))
        .assert_json_structure(json!({
            "next_page_url": [],
            "items": { "*": ["id", "first_name", "last_name", "title", "city", "state", "phone_number", "email", "overview"] },
        }));

    app.get("/subjects?page=1&per_page=10")
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({
            "total_items": 5,
            "total_pages": 1,
            "previous_page_url": null,
            "next_page_url": null,
        }));

    Ok(())
}

#[laravel::test]
async fn subjects_can_be_searched_and_ordered(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;

    Subject::factory()
        .state(|subject, _| {
            subject
                .first_name("Zelda")
                .last_name("Zephyr")
                .email("order-test-z@example.com")
        })
        .create()
        .await?;
    Subject::factory()
        .state(|subject, _| {
            subject
                .first_name("Amy")
                .last_name("Yellow")
                .email("order-test-a@example.com")
        })
        .create()
        .await?;

    app.get("/subjects?search=order-test&order_by=last_name&order=desc")
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 2 }))
        .assert_json_path("items.0.last_name", "Zephyr")
        .assert_json_path("items.1.last_name", "Yellow");

    Ok(())
}

#[laravel::test]
async fn a_subject_can_be_shown_to_its_owner_and_admins(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().create().await?;
    let own_subject = Subject::factory().for_(Subject::user, &basic).create().await?;

    app.get(format!("/subjects/{}", subject.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": subject.id,
            "first_name": subject.first_name,
            "last_name": subject.last_name,
            "title": subject.title,
            "city": subject.city,
            "state": subject.state,
            "phone_number": subject.phone_number,
            "email": subject.email,
            "overview": subject.overview,
        }));

    app.get(format!("/subjects/{}", subject.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/subjects/{}", own_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok();

    Ok(())
}

#[laravel::test]
async fn a_subject_can_be_created(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;

    app.post("/subjects")
        .acting_as(&admin)
        .json(subject_payload())
        .await
        .assert_created()
        .assert_json(json!({
            "first_name": "Test",
            "last_name": "Subject",
            "title": "Test Title",
            "city": "Test City",
            "state": "Test State",
            "phone_number": "555-555-5555",
            "email": "test@example.com",
            "overview": "Test Overview",
        }))
        .assert_json_structure(json!({ "id": [] }));

    app.post("/subjects")
        .acting_as(&basic)
        .json(subject_payload())
        .await
        .assert_created();

    Ok(())
}

#[laravel::test]
async fn a_subject_needs_a_first_name(app: Application) -> laravel::Result<()> {
    let basic = User::factory().basic().create().await?;

    app.post("/subjects")
        .acting_as(&basic)
        .json(json!({ "last_name": "Subject", "email": "not-an-email" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["first_name", "email"]);

    app.assert_database_empty("subjects").await;

    Ok(())
}

#[laravel::test]
async fn an_admin_can_assign_a_subject_to_another_user(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;

    let mut payload = subject_payload();
    payload["user"] = json!(basic.id);

    app.post("/subjects")
        .acting_as(&admin)
        .json(payload)
        .await
        .assert_created();

    app.assert_database_has("subjects", json!({ "user_id": basic.id }))
        .await;

    Ok(())
}

#[laravel::test]
async fn a_subject_can_be_updated_by_its_owner_and_admins(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().create().await?;
    let own_subject = Subject::factory().for_(Subject::user, &basic).create().await?;

    app.put(format!("/subjects/{}", subject.id))
        .acting_as(&admin)
        .json(subject_payload())
        .await
        .assert_ok()
        .assert_json(json!({
            "id": subject.id,
            "first_name": "Test",
            "last_name": "Subject",
        }));

    app.patch(format!("/subjects/{}", subject.id))
        .acting_as(&basic)
        .json(subject_payload())
        .await
        .assert_forbidden();

    app.patch(format!("/subjects/{}", own_subject.id))
        .acting_as(&basic)
        .json(subject_payload())
        .await
        .assert_ok()
        .assert_json(json!({
            "id": own_subject.id,
            "first_name": "Test",
        }));

    Ok(())
}

#[laravel::test]
async fn a_subject_can_be_deleted_with_its_children(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory()
        .has(Subject::highlights, SubjectHighlight::factory().count(2))
        .has(Subject::skills, Skill::factory().count(2))
        .create()
        .await?;
    let own_subject = Subject::factory().for_(Subject::user, &basic).create().await?;

    app.delete(format!("/subjects/{}", subject.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&subject).await;
    app.assert_database_empty("skills").await;
    app.assert_database_empty("subject_highlights").await;

    let surviving = Subject::factory().create().await?;

    app.delete(format!("/subjects/{}", surviving.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.assert_model_exists(&surviving).await;

    app.delete(format!("/subjects/{}", own_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok();

    app.assert_model_missing(&own_subject).await;

    Ok(())
}

#[laravel::test]
async fn a_partial_subject_update_keeps_omitted_fields(app: Application) -> laravel::Result<()> {
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().for_(Subject::user, &basic).create().await?;

    app.patch(format!("/subjects/{}", subject.id))
        .acting_as(&basic)
        .json(json!({ "first_name": "Renamed" }))
        .await
        .assert_ok()
        .assert_json(json!({
            "id": subject.id,
            "first_name": "Renamed",
            "last_name": subject.last_name,
            "title": subject.title,
            "city": subject.city,
            "state": subject.state,
            "phone_number": subject.phone_number,
            "email": subject.email,
            "overview": subject.overview,
        }));

    Ok(())
}

#[laravel::test]
async fn listing_subjects_requires_authentication(app: Application) {
    app.get("/subjects").await.assert_unauthorized();
}
