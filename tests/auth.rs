use app::http::guards::{issue_token, token_expiry};
use app::models::UserRole;
use app::models::{ApiToken, User};
use laravel::testing::prelude::*;
use laravel::time::Timestamp;

async fn token_for(user: &User, expires_at: Option<Timestamp>) -> laravel::Result<String> {
    let (_token, plain_text) = issue_token(user, "test", expires_at).await?;

    Ok(plain_text)
}

#[laravel::test]
async fn a_user_can_get_an_access_token_with_valid_credentials(app: Application) -> laravel::Result<()> {
    let user = create_user(&app, "test@example.com", "password").await?;

    app.post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await
        .assert_ok()
        .assert_json_structure(json!({
            "access_token": [],
            "type": [],
            "expires_in": [],
        }));

    app.assert_database_count("personal_access_tokens", 1).await;
    assert_eq!(
        ApiToken::query().first().await?.map(|token| token.tokenable_id),
        Some(user.id)
    );

    Ok(())
}

#[laravel::test]
async fn a_user_cannot_get_an_access_token_with_invalid_credentials(app: Application) -> laravel::Result<()> {
    create_user(&app, "test@example.com", "password").await?;

    app.post("/auth/login")
        .json(json!({ "email": "text@example.com", "password": "bad-password" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["email"]);

    app.assert_database_empty("personal_access_tokens").await;

    Ok(())
}

#[laravel::test]
async fn a_new_user_can_register(app: Application) {
    app.post("/auth/register")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await
        .assert_ok()
        .assert_json_path("type", "bearer");

    app.assert_database_has("users", json!({ "email": "test@example.com", "role": "basic" }))
        .await;
    app.assert_database_count("personal_access_tokens", 1).await;
}

#[laravel::test]
async fn a_new_user_cannot_register_with_an_existing_email(app: Application) -> laravel::Result<()> {
    create_user(&app, "existing@example.com", "password").await?;

    app.post("/auth/register")
        .json(json!({ "email": "existing@example.com", "password": "Password" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["email"]);

    Ok(())
}

#[laravel::test]
async fn the_authenticated_user_can_be_retrieved(app: Application) -> laravel::Result<()> {
    let user = User::factory().admin().create().await?;
    let plain_text = token_for(&user, None).await?;

    app.get("/auth/user")
        .token(&plain_text)
        .await
        .assert_ok()
        .assert_json(json!({
            "id": user.id,
            "email": user.email,
            "role": { "value": "admin", "label": "Admin" },
        }));

    Ok(())
}

#[laravel::test]
async fn the_returned_access_token_secret_works_on_its_own(app: Application) -> laravel::Result<()> {
    let user = create_user(&app, "test@example.com", "password").await?;

    let response = app
        .post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await;
    response.assert_ok();

    let secret = response
        .json()
        .get("access_token")
        .and_then(|value| value.as_str())
        .expect("login response has an access_token")
        .to_owned();

    app.get("/auth/user")
        .token(&secret)
        .await
        .assert_ok()
        .assert_json(json!({ "id": user.id }));

    Ok(())
}

#[laravel::test]
async fn the_user_endpoint_requires_authentication(app: Application) {
    app.get("/auth/user").await.assert_unauthorized();
}

#[laravel::test]
async fn a_token_can_be_refreshed(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let plain_text = token_for(&user, Some(token_expiry())).await?;

    let response = app.post("/auth/refresh").token(&plain_text).await;
    response.assert_ok().assert_json_structure(json!({
        "access_token": [],
        "expires_in": [],
        "type": [],
    }));

    let secret = response
        .json()
        .get("access_token")
        .and_then(|value| value.as_str())
        .expect("refresh response has an access_token")
        .to_owned();

    app.get("/auth/user").token(&secret).await.assert_ok();
    app.get("/auth/user").token(&plain_text).await.assert_unauthorized();

    Ok(())
}

#[laravel::test]
async fn a_token_that_never_expires_cannot_be_refreshed(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let plain_text = token_for(&user, None).await?;

    app.post("/auth/refresh")
        .token(&plain_text)
        .await
        .assert_unprocessable()
        .assert_invalid(&["access_token"]);

    Ok(())
}

#[laravel::test]
async fn refresh_requires_authentication(app: Application) {
    app.post("/auth/refresh").await.assert_unauthorized();
}

#[laravel::test]
async fn a_user_can_logout_with_an_expiring_token(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let plain_text = token_for(&user, Some(token_expiry())).await?;

    app.post("/auth/logout")
        .token(&plain_text)
        .await
        .assert_ok()
        .assert_json(json!({ "message": "Ok" }));

    app.get("/auth/user").token(&plain_text).await.assert_unauthorized();

    Ok(())
}

#[laravel::test]
async fn a_user_cannot_logout_with_a_token_that_never_expires(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let plain_text = token_for(&user, None).await?;

    app.post("/auth/logout")
        .token(&plain_text)
        .await
        .assert_unprocessable()
        .assert_invalid(&["token"]);

    app.get("/auth/user").token(&plain_text).await.assert_ok();

    Ok(())
}

#[laravel::test]
async fn a_new_user_cannot_register_with_a_short_password(app: Application) {
    app.post("/auth/register")
        .json(json!({ "email": "test@example.com", "password": "short" }))
        .await
        .assert_unprocessable()
        .assert_invalid(&["password"]);

    app.assert_database_empty("users").await;
}

#[laravel::test]
async fn repeated_failed_logins_are_throttled(app: Application) -> laravel::Result<()> {
    create_user(&app, "test@example.com", "password").await?;

    for _ in 0..4 {
        app.post("/auth/login")
            .json(json!({ "email": "test@example.com", "password": "wrong-password" }))
            .await
            .assert_unprocessable()
            .assert_invalid(&["email"]);
    }

    // A successful login clears the failed-attempt counter.
    app.post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "password" }))
        .await
        .assert_ok();

    for _ in 0..5 {
        app.post("/auth/login")
            .json(json!({ "email": "test@example.com", "password": "wrong-password" }))
            .await
            .assert_unprocessable()
            .assert_invalid(&["email"]);
    }

    app.post("/auth/login")
        .json(json!({ "email": "test@example.com", "password": "wrong-password" }))
        .await
        .assert_too_many_requests();

    Ok(())
}

#[laravel::test]
async fn last_used_at_is_only_refreshed_when_stale(app: Application) -> laravel::Result<()> {
    use laravel::model::update;

    let user = User::factory().create().await?;
    let plain_text = token_for(&user, Some(token_expiry())).await?;
    let mut token = ApiToken::query().first().await?.expect("a token row");

    app.get("/auth/user").token(&plain_text).await.assert_ok();

    let first_used = stored_last_used(token.id).await?;
    assert!(first_used.is_some());

    update!(token {
        last_used_at: laravel::now().minus(1.hours()).timestamp()
    })
    .await?;

    let stale = stored_last_used(token.id).await?.expect("stale timestamp");
    app.get("/auth/user").token(&plain_text).await.assert_ok();

    let refreshed = stored_last_used(token.id).await?.expect("refreshed timestamp");
    assert!(refreshed > stale);

    app.get("/auth/user").token(&plain_text).await.assert_ok();

    let again = stored_last_used(token.id).await?;
    assert_eq!(again, Some(refreshed));

    Ok(())
}

#[laravel::test]
async fn logout_requires_authentication(app: Application) {
    app.post("/auth/logout").await.assert_unauthorized();
}

async fn stored_last_used(id: laravel::str::Uuid) -> laravel::Result<Option<Timestamp>> {
    Ok(ApiToken::find(id).await?.expect("token row").last_used_at)
}

async fn create_user(_app: &Application, email: &str, password: &str) -> laravel::Result<User> {
    use laravel::model::create;

    create!(User {
        email,
        role: UserRole::Basic,
        password,
    })
    .await
}
