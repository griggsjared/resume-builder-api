use laravel::model::{create, update};
use laravel::str::{self, Uuid};
use laravel::time::Timestamp;

use crate::http::guards::{hash_token, token_expiry};
use crate::models::{ApiToken, User};

pub struct AccessTokensService;

impl AccessTokensService {
    /// Create a token for the user, returning the stored row and its plain text (`{id}|{secret}`).
    pub async fn generate(
        user: &User,
        name: &str,
        expires_at: Option<Timestamp>,
    ) -> laravel::Result<(ApiToken, String)> {
        let secret = str::random(40);

        let token = create!(ApiToken {
            tokenable_type: "User",
            tokenable_id: user.id,
            name,
            token: hash_token(&secret),
            expires_at,
        })
        .await?;

        let plain_text = format!("{}|{}", token.id, secret);

        Ok((token, plain_text))
    }

    /// Expire the given token and issue its replacement. Returns `None` when the
    /// token never expires or has already expired.
    pub async fn refresh(token: &ApiToken) -> laravel::Result<Option<(ApiToken, String)>> {
        if token.expires_at.is_none() || token.is_expired() {
            return Ok(None);
        }

        let name = token.name.clone();
        let owner = User::find_or_fail(token.tokenable_id).await?;

        let mut token = token.clone();
        update!(token {
            expires_at: laravel::now()
        })
        .await?;

        Self::generate(&owner, &name, Some(token_expiry())).await.map(Some)
    }

    pub async fn delete(token: &ApiToken) -> laravel::Result<()> {
        token.clone().delete().await
    }

    /// Revoke every token belonging to the user except `except`, when given.
    pub async fn revoke_all_for_user(user_id: Uuid, except: Option<Uuid>) -> laravel::Result<()> {
        let keep = except.map(|id| ApiToken::id.ne(id));

        ApiToken::query()
            .filter(ApiToken::tokenable_id.eq(user_id))
            .filter(keep)
            .delete()
            .await?;

        Ok(())
    }

    /// Delete every token whose expiry has passed and return how many were removed.
    /// Tokens that never expire are kept.
    pub async fn prune_expired() -> laravel::Result<u64> {
        ApiToken::query()
            .filter(ApiToken::expires_at.le(laravel::now().timestamp()))
            .delete()
            .await
    }
}
