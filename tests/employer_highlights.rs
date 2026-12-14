use app::models::{Employer, EmployerHighlight, Subject, User};
use laravel::testing::prelude::*;

#[laravel::test]
async fn highlights_are_paginated_for_an_employer(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(
                    Subject::employers,
                    Employer::factory()
                        .has(Employer::highlights, EmployerHighlight::factory().count(5))
                        .count(1),
                )
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(
            Subject::employers,
            Employer::factory()
                .has(Employer::highlights, EmployerHighlight::factory().count(15))
                .count(1),
        )
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();
    let employer = subject.employers().first().await?.expect("subject has employers");
    let basic_employer = basic_subject
        .employers()
        .first()
        .await?
        .expect("basic subject has employers");

    app.get(format!(
        "/subjects/{}/employers/{}/highlights?page=1&per_page=10",
        subject.id, employer.id
    ))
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
        "items": { "*": ["id", "content", "sort"] },
    }));

    app.get(format!(
        "/subjects/{}/employers/{}/highlights?page=1&per_page=10",
        subject.id, employer.id
    ))
    .acting_as(&basic)
    .await
    .assert_forbidden();

    app.get(format!(
        "/subjects/{}/employers/{}/highlights",
        basic_subject.id, basic_employer.id
    ))
    .acting_as(&basic)
    .await
    .assert_ok()
    .assert_json(json!({ "total_items": 5, "total_pages": 1 }));

    Ok(())
}

#[laravel::test]
async fn an_employer_highlight_can_be_shown_created_updated_and_deleted(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(
                    Subject::employers,
                    Employer::factory()
                        .has(Employer::highlights, EmployerHighlight::factory().count(5))
                        .count(1),
                )
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(
            Subject::employers,
            Employer::factory()
                .has(Employer::highlights, EmployerHighlight::factory().count(15))
                .count(1),
        )
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();
    let employer = subject.employers().first().await?.expect("subject has employers");
    let basic_employer = basic_subject
        .employers()
        .first()
        .await?
        .expect("basic subject has employers");
    let highlight = employer.highlights().first().await?.expect("employer has highlights");
    let basic_highlight = basic_employer
        .highlights()
        .first()
        .await?
        .expect("basic employer has highlights");

    app.get(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        subject.id, employer.id, highlight.id
    ))
    .acting_as(&admin)
    .await
    .assert_ok()
    .assert_json(json!({
        "id": highlight.id,
        "content": highlight.content,
        "sort": highlight.sort,
    }));

    app.get(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        subject.id, employer.id, highlight.id
    ))
    .acting_as(&basic)
    .await
    .assert_forbidden();

    app.post(format!("/subjects/{}/employers/{}/highlights", subject.id, employer.id))
        .acting_as(&basic)
        .json(json!({ "content": "Test" }))
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/employers/{}/highlights", subject.id, employer.id))
        .acting_as(&admin)
        .json(json!({ "content": "Test" }))
        .await
        .assert_created()
        .assert_json(json!({ "content": "Test", "sort": 9999 }));

    app.post(format!(
        "/subjects/{}/employers/{}/highlights",
        basic_subject.id, basic_employer.id
    ))
    .acting_as(&basic)
    .json(json!({ "content": "Test" }))
    .await
    .assert_created();

    app.put(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        subject.id, employer.id, highlight.id
    ))
    .acting_as(&admin)
    .json(json!({ "content": "Test", "sort": 1 }))
    .await
    .assert_ok()
    .assert_json(json!({ "id": highlight.id, "content": "Test", "sort": 1 }));

    app.patch(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        subject.id, employer.id, highlight.id
    ))
    .acting_as(&basic)
    .json(json!({ "content": "Test", "sort": 1 }))
    .await
    .assert_forbidden();

    app.patch(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        basic_subject.id, basic_employer.id, basic_highlight.id
    ))
    .acting_as(&basic)
    .json(json!({ "content": "Test", "sort": 1 }))
    .await
    .assert_ok();

    app.delete(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        subject.id, employer.id, highlight.id
    ))
    .acting_as(&admin)
    .await
    .assert_ok()
    .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&highlight).await;

    app.delete(format!(
        "/subjects/{}/employers/{}/highlights/{}",
        basic_subject.id, basic_employer.id, basic_highlight.id
    ))
    .acting_as(&basic)
    .await
    .assert_ok();

    app.assert_model_missing(&basic_highlight).await;

    Ok(())
}
