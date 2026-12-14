use laravel::auth::{Authenticatable, RememberToken, policy};
use laravel::hash::PasswordHash;
use laravel::model::{Faker, HasMany, IntoCreate, create, factory, model};
use laravel::prelude::*;
use laravel::str::Uuid;
use laravel::time::Timestamp;
use serde::{Deserialize, Serialize};

use crate::models::Subject;

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
pub enum UserRole {
    Admin,
    Basic,
}

impl UserRole {
    pub fn value(self) -> &'static str {
        match self {
            UserRole::Admin => "admin",
            UserRole::Basic => "basic",
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            UserRole::Admin => "Admin",
            UserRole::Basic => "Basic",
        }
    }

    pub fn is_admin(self) -> bool {
        matches!(self, UserRole::Admin)
    }
}

#[model]
#[derive(Authenticatable)]
pub struct User {
    pub id: Uuid,
    pub email: String,
    #[default]
    pub role: UserRole,
    #[serde(skip)]
    pub password: PasswordHash,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[has_many]
    pub subjects: HasMany<Subject>,
}

impl User {
    pub fn is_admin(&self) -> bool {
        self.role.is_admin()
    }
}

pub struct UserPolicy;

#[policy]
impl UserPolicy {
    pub fn view_any(_user: &User) -> bool {
        true
    }

    pub fn view(user: &User, model: &User) -> bool {
        user.is_admin() || user.id == model.id
    }

    pub fn create(user: &User) -> bool {
        user.is_admin()
    }

    pub fn update(user: &User, model: &User) -> bool {
        user.is_admin() || user.id == model.id
    }

    pub fn delete(user: &User, model: &User) -> bool {
        user.id != model.id && user.is_admin()
    }

    pub fn change_role(user: &User) -> bool {
        user.is_admin()
    }
}

#[factory(User)]
pub struct UserFactory;

impl UserFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<User> {
        create!(User {
            email: fake.unique().email(),
            role: UserRole::Basic,
            password: "password",
        })
    }

    pub fn admin(self) -> Self {
        self.state(|user, _| user.role(UserRole::Admin))
    }

    pub fn basic(self) -> Self {
        self.state(|user, _| user.role(UserRole::Basic))
    }
}
