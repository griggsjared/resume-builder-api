use laravel::auth::RequestGuard;
use laravel::container::singleton;
use laravel::model::update;
use laravel::prelude::*;
use laravel::time::Timestamp;
use sha2::{Digest, Sha256};

use crate::models::{ApiToken, User};
use crate::services::AccessTokensService;

pub const TOKEN_EXPIRATION_SECONDS: i64 = 3600;

// `last_used_at` is only rewritten once it is this old, so most authenticated
// requests stay read-only instead of paying for a write on every call.
const LAST_USED_REFRESH_SECONDS: i64 = 60;

#[singleton]
pub struct ApiTokens;

impl RequestGuard for ApiTokens {
    type User = User;

    async fn user(&self, request: &mut Request) -> laravel::Result<Option<User>> {
        let Some(mut token) = current_token(request).await? else {
            return Ok(None);
        };

        if token.is_expired() {
            return Ok(None);
        }

        let now = laravel::now().timestamp();
        let stale = token
            .last_used_at
            .is_none_or(|last_used| last_used.plus(LAST_USED_REFRESH_SECONDS.seconds()) <= now);

        if stale {
            update!(token { last_used_at: now }).await?;
        }

        User::find(token.tokenable_id).await
    }
}

pub fn hash_token(secret: &str) -> String {
    hex::encode(Sha256::digest(secret.as_bytes()))
}

fn secret_from(bearer: &str) -> &str {
    match bearer.rsplit_once('|') {
        Some((_id, secret)) => secret,
        None => bearer,
    }
}

/// Issue a token for a user, returning the stored row and the plain-text token (`{id}|{secret}`).
pub async fn issue_token(
    user: &User,
    name: &str,
    expires_at: Option<Timestamp>,
) -> laravel::Result<(ApiToken, String)> {
    AccessTokensService::generate(user, name, expires_at).await
}

pub fn token_expiry() -> Timestamp {
    laravel::now().plus(TOKEN_EXPIRATION_SECONDS.seconds()).timestamp()
}

pub async fn current_token(request: &Request) -> laravel::Result<Option<ApiToken>> {
    let Some(bearer) = request.bearer_token() else {
        return Ok(None);
    };

    let hash = hash_token(secret_from(bearer));

    ApiToken::first_where(ApiToken::token.eq(hash)).await
}
