pub mod educations;
pub mod employers;
pub mod highlights;
pub mod skills;

use laravel::http::Created;
use laravel::prelude::*;
use laravel::str::Uuid;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{ListQuery, Paginated, SubjectData};
use crate::models::{Subject, SubjectPolicy, User};
use crate::services::subjects::{SubjectInput, SubjectsService};

#[laravel::input(fills = Subject)]
#[validate(authorize(SubjectPolicy::create))]
pub struct StoreSubject {
    #[validate(required, max_length(255))]
    pub first_name: String,
    #[validate(max_length(255))]
    pub last_name: Option<String>,
    #[validate(max_length(255))]
    pub title: Option<String>,
    #[validate(max_length(255))]
    pub city: Option<String>,
    #[validate(max_length(255))]
    pub state: Option<String>,
    #[validate(max_length(255))]
    pub phone_number: Option<String>,
    #[validate(email, max_length(255))]
    pub email: Option<String>,
    pub overview: Option<String>,
    #[fill(skip)]
    #[validate(exists(User::id))]
    pub user: Option<Uuid>,
}

#[laravel::input(fills = Subject)]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct UpdateSubject {
    #[validate(required, max_length(255))]
    pub first_name: String,
    #[validate(max_length(255))]
    pub last_name: Sometimes<Option<String>>,
    #[validate(max_length(255))]
    pub title: Sometimes<Option<String>>,
    #[validate(max_length(255))]
    pub city: Sometimes<Option<String>>,
    #[validate(max_length(255))]
    pub state: Sometimes<Option<String>>,
    #[validate(max_length(255))]
    pub phone_number: Sometimes<Option<String>>,
    #[validate(email, max_length(255))]
    pub email: Sometimes<Option<String>>,
    pub overview: Sometimes<Option<String>>,
    #[fill(skip)]
    #[validate(exists(User::id))]
    pub user: Sometimes<Option<Uuid>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<SubjectData>>> {
    user.authorize(SubjectPolicy::view_any, ()).await?;

    let desc = filters.desc();
    let mut query = Subject::query()
        .filter(Subject::authorized(&user))
        .filter(filters.search.as_deref().map(Subject::search));

    query = match filters.order_by.as_deref() {
        Some("first_name") => {
            if desc {
                query.order_by(Subject::first_name.desc())
            } else {
                query.order_by(Subject::first_name)
            }
        }
        Some("last_name") => {
            if desc {
                query.order_by(Subject::last_name.desc())
            } else {
                query.order_by(Subject::last_name)
            }
        }
        Some("title") => {
            if desc {
                query.order_by(Subject::title.desc())
            } else {
                query.order_by(Subject::title)
            }
        }
        Some("email") => {
            if desc {
                query.order_by(Subject::email.desc())
            } else {
                query.order_by(Subject::email)
            }
        }
        Some("phone") => {
            if desc {
                query.order_by(Subject::phone_number.desc())
            } else {
                query.order_by(Subject::phone_number)
            }
        }
        Some("city") => {
            if desc {
                query.order_by(Subject::city.desc())
            } else {
                query.order_by(Subject::city)
            }
        }
        Some("state") => {
            if desc {
                query.order_by(Subject::state.desc())
            } else {
                query.order_by(Subject::state)
            }
        }
        _ => {
            if desc {
                query
                    .order_by(Subject::last_name.desc())
                    .order_by(Subject::first_name.desc())
            } else {
                query.order_by(Subject::last_name).order_by(Subject::first_name)
            }
        }
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(Authenticated(user): Authenticated<User>, subject: Subject) -> laravel::Result<Json<SubjectData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(SubjectData::from(subject)))
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(form): Valid<StoreSubject>,
) -> laravel::Result<Created<SubjectData>> {
    let user_id = if user.can(SubjectPolicy::assign_user, ()).await? {
        form.user.unwrap_or(user.id)
    } else {
        user.id
    };

    let created = SubjectsService::upsert(SubjectInput {
        id: None,
        user_id: Some(Some(user_id)),
        first_name: form.first_name,
        last_name: form.last_name,
        title: form.title,
        city: form.city,
        state: form.state,
        phone_number: form.phone_number,
        email: form.email,
        overview: form.overview,
        highlights: None,
        skills: None,
        employers: None,
        education: None,
    })
    .await?;

    Ok(Created(SubjectData::from(created)))
}

pub async fn update(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    Valid(form): Valid<UpdateSubject>,
) -> laravel::Result<Json<SubjectData>> {
    let user_id = match form.user {
        Sometimes::Present(Some(assigned)) if user.can(SubjectPolicy::assign_user, ()).await? => Some(assigned),
        Sometimes::Present(None) if user.can(SubjectPolicy::assign_user, ()).await? => None,
        _ => subject.user_id,
    };

    let subject = SubjectsService::upsert(SubjectInput {
        id: Some(subject.id),
        user_id: Some(user_id),
        first_name: form.first_name,
        last_name: match form.last_name {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.last_name.clone(),
        },
        title: match form.title {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.title.clone(),
        },
        city: match form.city {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.city.clone(),
        },
        state: match form.state {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.state.clone(),
        },
        phone_number: match form.phone_number {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.phone_number.clone(),
        },
        email: match form.email {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.email.clone(),
        },
        overview: match form.overview {
            Sometimes::Present(value) => value,
            Sometimes::Missing => subject.overview.clone(),
        },
        highlights: None,
        skills: None,
        employers: None,
        education: None,
    })
    .await?;

    Ok(Json(SubjectData::from(subject)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::delete, &subject).await?;

    SubjectsService::delete(&subject).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
