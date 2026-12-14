use laravel::model::model;
use laravel::str::Uuid;
use laravel::time::Dates;
use laravel::time::Timestamp;

#[model(table = "personal_access_tokens")]
pub struct ApiToken {
    pub id: Uuid,
    pub tokenable_type: String,
    pub tokenable_id: Uuid,
    pub name: String,
    pub token: String,
    pub abilities: Option<String>,
    pub last_used_at: Option<Timestamp>,
    pub expires_at: Option<Timestamp>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

impl ApiToken {
    pub fn expires_in(&self) -> i64 {
        match self.expires_at {
            Some(expires_at) => laravel::now().timestamp().diff_in_seconds(&expires_at),
            None => 0,
        }
    }

    pub fn is_expired(&self) -> bool {
        self.expires_at
            .is_some_and(|expires_at| expires_at <= laravel::now().timestamp())
    }
}
