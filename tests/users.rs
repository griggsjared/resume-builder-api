use app::http::guards::issue_token;
use app::models::User;
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_are_paginated_and_scoped_to_the_caller(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    User::factory().count(38).create().await?;

    app.get("/users?page=1&per_page=10")
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "total_items": 40,
            "total_pages": 4,
            "previous_page_url": null,
        }))
        .assert_json_structure(json!({
            "next_page_url": [],
            "items": { "*": ["id", "email", { "role": ["value", "label"] }] },
        }));

    app.get("/users?page=1&per_page=10")
        .acting_as(&basic)
        .await
        .assert_ok()
        .assert_json(json!({
            "total_items": 1,
            "total_pages": 1,
            "previous_page_url": null,
            "next_page_url": null,
        }));

    Ok(())
}

#[laravel::test]
async fn users_can_be_searched_and_filtered_by_role(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    User::factory()
        .basic()
        .state(|user, _| user.email("findme-z@example.com"))
        .create()
        .await?;
    User::factory()
        .admin()
        .state(|user, _| user.email("findme-a@example.com"))
        .create()
        .await?;

    app.get("/users?search=findme&order_by=email&order=asc")
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 2 }))
        .assert_json_path("items.0.email", "findme-a@example.com")
        .assert_json_path("items.1.email", "findme-z@example.com");

    app.get("/users?role=admin")
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "total_items": 2 }));

    Ok(())
}

#[laravel::test]
async fn a_user_can_be_shown_to_admins_and_themselves_only(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let target = User::factory().basic().create().await?;

    app.get(format!("/users/{}", target.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": target.id,
            "email": target.email,
            "role": { "value": "basic", "label": "Basic" },
        }));

    app.get(format!("/users/{}", target.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.get(format!("/users/{}", basic.id))
        .acting_as(&basic)
        .await
        .assert_ok();

    Ok(())
}

#[laravel::test]
async fn an_admin_can_create_a_user_with_any_role(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;

    app.post("/users")
        .acting_as(&admin)
        .json(json!({
            "email": "test@example.com",
            "password": "password",
            "role": "admin",
        }))
        .await
        .assert_created()
        .assert_json(json!({
            "email": "test@example.com",
            "role": { "value": "admin", "label": "Admin" },
        }))
        .assert_json_structure(json!({ "id": [] }));

    app.assert_database_has("users", json!({ "email": "test@example.com", "role": "admin" }))
        .await;

    app.post("/users")
        .acting_as(&basic)
        .json(json!({
            "email": "other@example.com",
            "password": "password",
            "role": "admin",
        }))
        .await
        .assert_forbidden();

    app.assert_database_missing("users", json!({ "email": "other@example.com" }))
        .await;

    Ok(())
}

#[laravel::test]
async fn creating_a_user_needs_a_unique_email_and_a_valid_role(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;

    app.post("/users")
        .acting_as(&admin)
        .json(json!({ "email": "not-an-email", "password": "password", "role": "root" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["email", "role"]);

    Ok(())
}

#[laravel::test]
async fn a_user_can_be_updated_by_admins_and_by_themselves(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let target = User::factory().basic().create().await?;

    app.patch(format!("/users/{}", target.id))
        .acting_as(&admin)
        .json(json!({
            "email": "test@example.com",
            "password": "password",
            "role": "admin",
        }))
        .await
        .assert_ok()
        .assert_json(json!({
            "id": target.id,
            "email": "test@example.com",
            "role": { "value": "admin", "label": "Admin" },
        }));

    app.patch(format!("/users/{}", target.id))
        .acting_as(&basic)
        .json(json!({
            "email": "taken@example.com",
            "password": "password",
            "role": "admin",
        }))
        .await
        .assert_forbidden();

    app.patch(format!("/users/{}", basic.id))
        .acting_as(&basic)
        .json(json!({
            "email": "newemail@example.com",
            "password": "password",
            "role": "admin",
        }))
        .await
        .assert_ok()
        .assert_json(json!({
            "id": basic.id,
            "email": "newemail@example.com",
            "role": { "value": "basic", "label": "Basic" },
        }));

    Ok(())
}

#[laravel::test]
async fn a_user_can_be_deleted_by_an_admin_but_not_themselves(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;
    let basic = User::factory().basic().create().await?;
    let target = User::factory().basic().create().await?;
    let (token, _plain_text) = issue_token(&target, "test", None).await?;

    app.delete(format!("/users/{}", target.id))
        .acting_as(&admin)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.assert_model_missing(&target).await;
    app.assert_model_missing(&token).await;

    app.delete(format!("/users/{}", basic.id))
        .acting_as(&basic)
        .await
        .assert_forbidden();

    app.delete(format!("/users/{}", admin.id))
        .acting_as(&admin)
        .await
        .assert_forbidden();

    app.assert_model_exists(&basic).await;
    app.assert_model_exists(&admin).await;

    Ok(())
}

#[laravel::test]
async fn a_password_must_be_at_least_8_characters(app: Application) -> laravel::Result<()> {
    let admin = User::factory().admin().create().await?;

    app.post("/users")
        .acting_as(&admin)
        .json(json!({ "email": "test@example.com", "password": "short" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["password"]);

    app.patch(format!("/users/{}", admin.id))
        .acting_as(&admin)
        .json(json!({ "email": admin.email, "password": "short" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["password"]);

    Ok(())
}

#[laravel::test]
async fn changing_a_password_revokes_other_tokens_but_keeps_the_current_one(app: Application) -> laravel::Result<()> {
    let user = User::factory()
        .basic()
        .state(|user, _| user.email("test@example.com"))
        .create()
        .await?;

    let response = app
        .post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await;
    response.assert_ok();

    let current = response
        .json()
        .get("access_token")
        .and_then(|value| value.as_str())
        .expect("login response has an access_token")
        .to_owned();

    let (_other_token, other_plain_text) =
        app::services::AccessTokensService::generate(&user, "other-device", None).await?;

    app.patch(format!("/users/{}", user.id))
        .token(&current)
        .json(json!({ "email": "test@example.com", "password": "new-password" }))
        .await
        .assert_ok();

    app.get("/auth/user").token(&current).await.assert_ok();
    app.get("/auth/user")
        .token(&other_plain_text)
        .await
        .assert_unauthorized();

    app.post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await
        .assert_unprocessable();

    app.post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "new-password" }))
        .await
        .assert_ok();

    Ok(())
}

#[laravel::test]
async fn listing_users_requires_authentication(app: Application) {
    app.get("/users").await.assert_unauthorized();
}
