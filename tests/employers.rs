use app::models::{Employer, Subject, User};
use laravel::testing::prelude::*;

fn employer_payload() -> serde_json::Value {
    json!({
        "name": "Test",
        "city": "Test City",
        "state": "Test State",
        "started_at": "2020-01-01",
        "ended_at": "2020-02-01",
    })
}

#[laravel::test]
async fn employers_are_paginated_for_a_subject(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::employers, Employer::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::employers, Employer::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();

    app.get(format!("/subjects/{}/employers?page=1&per_page=10", subject.id))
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
            "items": { "*": ["id", "name", "city", "state", "started_at", "ended_at", "is_current"] },
        }));

    app.get(format!("/subjects/{}/employers?page=1&per_page=10", subject.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/subjects/{}/employers?page=1&per_page=10", basic_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 5, "total_pages": 1 }));

    Ok(())
}

#[laravel::test]
async fn an_employer_can_be_shown_created_updated_and_deleted(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::employers, Employer::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::employers, Employer::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();
    let employer = subject.employers().first().await?.expect("subject has employers");
    let basic_employer = basic_subject
        .employers()
        .first()
        .await?
        .expect("basic subject has employers");

    app.get(format!("/subjects/{}/employers/{}", subject.id, employer.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": employer.id,
            "name": employer.name,
            "city": employer.city,
            "state": employer.state,
            "started_at": employer.started_at.map(|date| format!("{date}T00:00:00+00:00")),
            "ended_at": employer.ended_at.map(|date| format!("{date}T00:00:00+00:00")),
            "is_current": employer.is_current(),
        }));

    app.get(format!("/subjects/{}/employers/{}", subject.id, employer.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/employers", subject.id))
        .acting_as(&basic)
        .json(employer_payload())
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/employers", subject.id))
        .acting_as(&admin)
        .json(employer_payload())
        .await
        .assert_created()
        .assert_json(json!({
            "name": "Test",
            "city": "Test City",
            "state": "Test State",
            "started_at": "2020-01-01T00:00:00+00:00",
            "ended_at": "2020-02-01T00:00:00+00:00",
            "is_current": false,
        }))
        .assert_json_structure(json!({ "id": [] }));

    app.post(format!("/subjects/{}/employers", basic_subject.id))
        .acting_as(&basic)
        .json(employer_payload())
        .await
        .assert_created();

    app.put(format!("/subjects/{}/employers/{}", subject.id, employer.id))
        .acting_as(&admin)
        .json(employer_payload())
        .await
        .assert_ok()
        .assert_json(json!({
            "id": employer.id,
            "name": "Test",
            "city": "Test City",
            "state": "Test State",
            "started_at": "2020-01-01T00:00:00+00:00",
            "ended_at": "2020-02-01T00:00:00+00:00",
            "is_current": false,
        }));

    app.patch(format!("/subjects/{}/employers/{}", subject.id, employer.id))
        .acting_as(&basic)
        .json(employer_payload())
        .await
        .assert_forbidden();

    app.patch(format!(
        "/subjects/{}/employers/{}",
        basic_subject.id, basic_employer.id
    ))
    .acting_as(&basic)
    .json(employer_payload())
    .await
    .assert_ok();

    app.delete(format!("/subjects/{}/employers/{}", subject.id, employer.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&employer).await;

    app.delete(format!(
        "/subjects/{}/employers/{}",
        basic_subject.id, basic_employer.id
    ))
    .acting_as(&basic)
    .await
    .assert_ok();

    app.assert_model_missing(&basic_employer).await;

    Ok(())
}

#[laravel::test]
async fn an_employer_needs_name_city_and_state_and_sane_dates(app: Application) -> laravel::Result<()> {
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().for_(Subject::user, &basic).create().await?;

    app.post(format!("/subjects/{}/employers", subject.id))
        .acting_as(&basic)
        .json(json!({
            "name": "Test",
            "started_at": "2020-02-01",
            "ended_at": "2020-01-01",
        }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["city", "state", "ended_at"]);

    Ok(())
}
