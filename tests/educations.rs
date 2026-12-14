use app::models::{Education, Subject, User};
use laravel::testing::prelude::*;

fn education_payload() -> serde_json::Value {
    json!({
        "name": "Test",
        "city": "Test City",
        "state": "Test State",
        "major_degree": "Test Major",
        "earned_major_degree": true,
        "minor_degree": "Test Minor",
        "earned_minor_degree": true,
        "started_at": "2020-01-01",
        "ended_at": "2020-02-01",
    })
}

#[laravel::test]
async fn education_is_paginated_for_a_subject(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::education, Education::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::education, Education::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();

    app.get(format!("/subjects/{}/educations?page=1&per_page=10", subject.id))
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
            "items": { "*": ["id", "name", "city", "state", "started_at", "ended_at", "major_degree", "earned_major_degree", "minor_degree", "earned_minor_degree", "is_current"] },
        }));

    app.get(format!("/subjects/{}/educations?page=1&per_page=10", subject.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/subjects/{}/educations?page=1&per_page=10", basic_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 5, "total_pages": 1 }));

    Ok(())
}

#[laravel::test]
async fn an_education_can_be_shown_created_updated_and_deleted(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::education, Education::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::education, Education::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();
    let education = subject.education().first().await?.expect("subject has education");
    let basic_education = basic_subject
        .education()
        .first()
        .await?
        .expect("basic subject has education");

    app.get(format!("/subjects/{}/educations/{}", subject.id, education.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": education.id,
            "name": education.name,
            "city": education.city,
            "state": education.state,
            "started_at": education.started_at.map(|date| format!("{date}T00:00:00+00:00")),
            "ended_at": education.ended_at.map(|date| format!("{date}T00:00:00+00:00")),
            "is_current": education.is_current(),
        }));

    app.get(format!("/subjects/{}/educations/{}", subject.id, education.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/educations", subject.id))
        .acting_as(&basic)
        .json(education_payload())
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/educations", subject.id))
        .acting_as(&admin)
        .json(education_payload())
        .await
        .assert_created()
        .assert_json(json!({
            "name": "Test",
            "city": "Test City",
            "state": "Test State",
            "major_degree": "Test Major",
            "earned_major_degree": true,
            "minor_degree": "Test Minor",
            "earned_minor_degree": true,
            "started_at": "2020-01-01T00:00:00+00:00",
            "ended_at": "2020-02-01T00:00:00+00:00",
            "is_current": false,
        }))
        .assert_json_structure(json!({ "id": [] }));

    app.post(format!("/subjects/{}/educations", basic_subject.id))
        .acting_as(&basic)
        .json(education_payload())
        .await
        .assert_created();

    app.put(format!("/subjects/{}/educations/{}", subject.id, education.id))
        .acting_as(&admin)
        .json(education_payload())
        .await
        .assert_ok()
        .assert_json(json!({
            "id": education.id,
            "name": "Test",
            "city": "Test City",
            "state": "Test State",
            "major_degree": "Test Major",
            "earned_major_degree": true,
            "minor_degree": "Test Minor",
            "earned_minor_degree": true,
            "started_at": "2020-01-01T00:00:00+00:00",
            "ended_at": "2020-02-01T00:00:00+00:00",
            "is_current": false,
        }));

    app.patch(format!("/subjects/{}/educations/{}", subject.id, education.id))
        .acting_as(&basic)
        .json(education_payload())
        .await
        .assert_forbidden();

    app.patch(format!(
        "/subjects/{}/educations/{}",
        basic_subject.id, basic_education.id
    ))
    .acting_as(&basic)
    .json(education_payload())
    .await
    .assert_ok();

    app.delete(format!("/subjects/{}/educations/{}", subject.id, education.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&education).await;

    app.delete(format!(
        "/subjects/{}/educations/{}",
        basic_subject.id, basic_education.id
    ))
    .acting_as(&basic)
    .await
    .assert_ok();

    app.assert_model_missing(&basic_education).await;

    Ok(())
}
