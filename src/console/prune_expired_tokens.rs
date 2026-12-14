use laravel::console::{Console, command};

use crate::services::AccessTokensService;

/// Delete expired access tokens.
#[command("tokens:prune-expired")]
pub async fn prune_expired_tokens(console: &mut Console) -> laravel::Result<()> {
    let deleted = AccessTokensService::prune_expired().await?;

    console.line(format!("Pruned {deleted} expired access tokens."));

    Ok(())
}
