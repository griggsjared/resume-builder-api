use app::models::{Subject, SubjectHighlight, User};
use laravel::testing::prelude::*;

#[laravel::test]
async fn highlights_are_paginated_for_a_subject(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::highlights, SubjectHighlight::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::highlights, SubjectHighlight::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();

    app.get(format!("/subjects/{}/highlights?page=1&per_page=10", subject.id))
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

    app.get(format!("/subjects/{}/highlights?page=1&per_page=10", subject.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/subjects/{}/highlights?page=1&per_page=10", basic_subject.id))
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 5, "total_pages": 1 }));

    Ok(())
}

#[laravel::test]
async fn a_partial_highlight_update_keeps_the_sort(app: Application) -> laravel::Result<()> {
    let basic = User::factory().basic().create().await?;
    let subject = Subject::factory().for_(Subject::user, &basic).create().await?;
    let highlight = SubjectHighlight::factory()
        .for_(SubjectHighlight::subject, &subject)
        .create()
        .await?;

    app.patch(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&basic)
        .json(json!({ "content": "Rewritten" }))
        .await
        .assert_ok()
        .assert_json(json!({
            "id": highlight.id,
            "content": "Rewritten",
            "sort": highlight.sort,
        }));

    Ok(())
}

#[laravel::test]
async fn a_highlight_can_be_shown_created_updated_and_deleted(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory()
        .basic()
        .has(
            User::subjects,
            Subject::factory()
                .has(Subject::highlights, SubjectHighlight::factory().count(5))
                .count(1),
        )
        .create()
        .await?;
    let subject = Subject::factory()
        .has(Subject::highlights, SubjectHighlight::factory().count(15))
        .create()
        .await?;
    let basic_subject = basic.subjects.first().expect("basic user has a subject").clone();
    let highlight = subject.highlights().first().await?.expect("subject has highlights");
    let basic_highlight = basic_subject
        .highlights()
        .first()
        .await?
        .expect("basic subject has highlights");

    app.get(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": highlight.id,
            "content": highlight.content,
            "sort": highlight.sort,
        }));

    app.get(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/highlights", subject.id))
        .acting_as(&basic)
        .json(json!({ "content": "Test" }))
        .await
        .assert_forbidden();

    app.post(format!("/subjects/{}/highlights", subject.id))
        .acting_as(&admin)
        .json(json!({ "content": "Test" }))
        .await
        .assert_created()
        .assert_json(json!({ "content": "Test", "sort": 9999 }))
        .assert_json_structure(json!({ "id": [] }));

    app.post(format!("/subjects/{}/highlights", basic_subject.id))
        .acting_as(&basic)
        .json(json!({ "content": "Test" }))
        .await
        .assert_created();

    app.put(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&admin)
        .json(json!({ "content": "Test", "sort": 1 }))
        .await
        .assert_ok()
        .assert_json(json!({ "id": highlight.id, "content": "Test", "sort": 1 }));

    app.patch(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&basic)
        .json(json!({ "content": "Test", "sort": 1 }))
        .await
        .assert_forbidden();

    app.patch(format!(
        "/subjects/{}/highlights/{}",
        basic_subject.id, basic_highlight.id
    ))
    .acting_as(&basic)
    .json(json!({ "content": "Test", "sort": 1 }))
    .await
    .assert_ok();

    app.delete(format!("/subjects/{}/highlights/{}", subject.id, highlight.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&highlight).await;

    app.delete(format!(
        "/subjects/{}/highlights/{}",
        basic_subject.id, basic_highlight.id
    ))
    .acting_as(&basic)
    .await
    .assert_ok();

    app.assert_model_missing(&basic_highlight).await;

    Ok(())
}
