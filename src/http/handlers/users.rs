use laravel::hash::Password;
use laravel::http::Created;
use laravel::prelude::*;
use laravel::validation::{Sometimes, ValidRequest};
use serde_json::json;

use crate::http::api_data::{Paginated, UserData};
use crate::http::guards::current_token;
use crate::models::{User, UserPolicy, UserRole};
use crate::services::AccessTokensService;
use crate::services::users::{UserInput, UsersService};

#[laravel::query]
pub struct UsersQuery {
    pub search: Option<String>,
    pub order: Option<String>,
    pub order_by: Option<String>,
    pub per_page: Option<u64>,
    pub role: Option<UserRole>,
}

#[laravel::input]
#[validate(authorize(UserPolicy::create))]
pub struct StoreUser {
    #[transform(lowercase)]
    #[validate(required, email, max_length(255), unique(User::email))]
    pub email: String,
    #[validate(required, min_length(8), max_length(255))]
    pub password: Password,
    #[validate(one_of(["admin", "basic"]))]
    pub role: Option<UserRole>,
}

#[laravel::input]
#[validate(authorize(UserPolicy::update, route("user")))]
pub struct UpdateUser {
    #[transform(lowercase)]
    #[validate(required, email, max_length(255), unique(User::email, ignore = route("user")))]
    pub email: String,
    #[validate(min_length(8), max_length(255))]
    pub password: Sometimes<Option<Password>>,
    #[validate(one_of(["admin", "basic"]))]
    pub role: Sometimes<Option<UserRole>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    Query(filters): Query<UsersQuery>,
) -> laravel::Result<Json<Paginated<UserData>>> {
    user.authorize(UserPolicy::view_any, ()).await?;

    let search = filters.search.as_deref().map(|term| User::email.contains(term));
    let authorized = if user.is_admin() {
        None
    } else {
        Some(User::id.eq(user.id))
    };
    let role = filters.role.map(|role| User::role.eq(role));

    let desc = filters.order.as_deref() == Some("desc");
    let mut query = User::query().filter(search).filter(authorized).filter(role);

    query = match filters.order_by.as_deref() {
        Some("email") => {
            if desc {
                query.order_by(User::email.desc())
            } else {
                query.order_by(User::email)
            }
        }
        Some("role") => {
            if desc {
                query.order_by(User::role.desc())
            } else {
                query.order_by(User::role)
            }
        }
        Some("updated_at") => {
            if desc {
                query.order_by(User::updated_at.desc())
            } else {
                query.order_by(User::updated_at)
            }
        }
        _ => {
            if desc {
                query.order_by(User::created_at.desc())
            } else {
                query.order_by(User::created_at)
            }
        }
    };

    let paginator = query
        .paginate(filters.per_page.unwrap_or(20).max(1))
        .await?
        .with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(Authenticated(user): Authenticated<User>, target: User) -> laravel::Result<Json<UserData>> {
    user.authorize(UserPolicy::view, &target).await?;

    Ok(Json(UserData::from(target)))
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(form): Valid<StoreUser>,
) -> laravel::Result<Created<UserData>> {
    let role = if user.can(UserPolicy::change_role, ()).await? {
        form.role.unwrap_or(UserRole::Basic)
    } else {
        UserRole::Basic
    };

    let created = UsersService::upsert(UserInput {
        id: None,
        email: form.email,
        role,
        password: Some(form.password),
    })
    .await?;

    Ok(Created(UserData::from(created)))
}

pub async fn update(
    Authenticated(user): Authenticated<User>,
    target: User,
    form: ValidRequest<UpdateUser>,
) -> laravel::Result<Json<UserData>> {
    let role = if user.can(UserPolicy::change_role, ()).await? {
        match form.role {
            Sometimes::Present(Some(role)) => role,
            Sometimes::Present(None) => target.role,
            Sometimes::Missing => target.role,
        }
    } else {
        target.role
    };

    let password_changed = matches!(&form.password, Sometimes::Present(Some(_)));

    let password = match &form.password {
        Sometimes::Present(Some(password)) => Some(password.clone()),
        _ => None,
    };

    let keep_token_id = if password_changed {
        current_token(form.request()).await?.map(|token| token.id)
    } else {
        None
    };

    let target = UsersService::upsert(UserInput {
        id: Some(target.id),
        email: form.email.clone(),
        role,
        password,
    })
    .await?;

    if password_changed {
        AccessTokensService::revoke_all_for_user(target.id, keep_token_id).await?;
    }

    Ok(Json(UserData::from(target)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    target: User,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(UserPolicy::delete, &target).await?;

    UsersService::delete(&target).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
