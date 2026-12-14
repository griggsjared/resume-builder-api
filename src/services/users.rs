use laravel::hash::Password;
use laravel::model::{create, update};
use laravel::str::Uuid;

use crate::models::{ApiToken, User, UserRole};

pub struct UserInput {
    pub id: Option<Uuid>,
    pub email: String,
    pub role: UserRole,
    pub password: Option<Password>,
}

pub struct UsersService;

impl UsersService {
    /// Create the user, or update the one with `input.id` when it exists.
    /// The password is only changed when `input.password` is present.
    pub async fn upsert(input: UserInput) -> laravel::Result<User> {
        if let Some(user) = match input.id {
            Some(id) => User::find(id).await?,
            None => None,
        } {
            let mut user = user;

            match &input.password {
                Some(password) => {
                    update!(user {
                        email: &input.email,
                        role: input.role,
                        password,
                    })
                    .await?;
                }
                None => {
                    update!(user {
                        email: &input.email,
                        role: input.role,
                    })
                    .await?;
                }
            }

            return Ok(user);
        }

        let password = input.password.expect("creating a user requires a password");

        create!(User {
            email: &input.email,
            role: input.role,
            password: &password,
        })
        .await
    }

    /// Delete the user's access tokens, then the user.
    pub async fn delete(user: &User) -> laravel::Result<()> {
        ApiToken::query()
            .filter(ApiToken::tokenable_id.eq(user.id))
            .delete()
            .await?;
        user.clone().delete().await
    }
}
