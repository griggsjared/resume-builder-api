use laravel::hash::{self, Password};
use laravel::model::update;
use laravel::prelude::*;
use laravel::rate_limit::{self, Limit};
use laravel::validation::{ValidRequest, invalid};
use serde_json::json;

use crate::http::api_data::{AccessTokenData, UserData};
use crate::http::guards::{current_token, token_expiry};
use crate::models::{User, UserRole};
use crate::services::AccessTokensService;
use crate::services::users::{UserInput, UsersService};

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[transform(lowercase)]
    #[validate(required, email)]
    pub email: String,
    #[validate(required)]
    pub password: Password,
}

#[laravel::input]
#[validate(anyone)]
pub struct Register {
    #[transform(lowercase)]
    #[validate(required, email, max_length(255), unique(User::email))]
    pub email: String,
    #[validate(required, min_length(8), max_length(255))]
    pub password: Password,
}

pub async fn login(form: ValidRequest<Login>) -> laravel::Result<Json<AccessTokenData>> {
    let limit = Limit::per_minute(5);
    let key = format!("login:{}|{}", form.email, form.request().ip());

    rate_limit::check(&key, limit).await??;

    // Spend the same bcrypt time whether or not the account exists, so failed
    // logins can't be used to enumerate registered emails.
    let user = User::first_where(User::email.eq(form.email.as_str())).await?;

    let matches = match &user {
        Some(user) if hash::needs_rehash(&user.password) => {
            tokio::join!(hash::check(&form.password, &user.password), hash::make(&form.password)).0
        }
        Some(user) => hash::check(&form.password, &user.password).await,
        None => {
            let _ = hash::make(&form.password).await;
            false
        }
    };

    let Some(mut user) = user.filter(|_| matches) else {
        rate_limit::hit(&key, limit).await?;
        tracing::info!(email = form.email.as_str(), "failed login attempt");
        invalid!(email => "Login credentials were incorrect.");
    };

    if hash::needs_rehash(&user.password) {
        let password = hash::make(&form.password).await?;
        update!(user { password }).await?;
    }

    rate_limit::clear(&key).await?;

    let (token, plain_text) = AccessTokensService::generate(&user, "login-token", Some(token_expiry())).await?;

    Ok(Json(AccessTokenData::from_token(&token, &plain_text)))
}

pub async fn register(Valid(form): Valid<Register>) -> laravel::Result<Json<AccessTokenData>> {
    let user = UsersService::upsert(UserInput {
        id: None,
        email: form.email,
        role: UserRole::Basic,
        password: Some(form.password),
    })
    .await?;

    let (token, plain_text) = AccessTokensService::generate(&user, "login-token", Some(token_expiry())).await?;

    Ok(Json(AccessTokenData::from_token(&token, &plain_text)))
}

pub async fn user(Authenticated(user): Authenticated<User>) -> Json<UserData> {
    Json(UserData::from(user))
}

pub async fn refresh(
    Authenticated(_user): Authenticated<User>,
    request: Request,
) -> laravel::Result<Json<AccessTokenData>> {
    let Some(token) = current_token(&request).await? else {
        laravel::abort!(401);
    };

    let Some((new_token, plain_text)) = AccessTokensService::refresh(&token).await? else {
        invalid!(access_token => "The current access token cannot be refreshed.");
    };

    Ok(Json(AccessTokenData::from_token(&new_token, &plain_text)))
}

pub async fn logout(
    Authenticated(_user): Authenticated<User>,
    request: Request,
) -> laravel::Result<Json<serde_json::Value>> {
    let Some(token) = current_token(&request).await? else {
        laravel::abort!(401);
    };

    if token.expires_at.is_none() {
        invalid!(token => "The current access token cannot be used to logout.");
    }

    AccessTokensService::delete(&token).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
