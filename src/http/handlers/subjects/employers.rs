pub mod highlights;

use laravel::http::Created;
use laravel::prelude::*;
use laravel::time::civil::Date;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{EmployerData, ListQuery, Paginated};
use crate::models::{Employer, Subject, SubjectPolicy, User};
use crate::services::employers::{EmployerInput, EmployersService};

#[laravel::input(fills = Employer)]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct StoreEmployer {
    #[validate(required)]
    pub name: String,
    #[validate(required)]
    pub city: String,
    #[validate(required)]
    pub state: String,
    #[validate(date)]
    pub started_at: Option<Date>,
    #[validate(date, after(started_at))]
    pub ended_at: Option<Date>,
}

#[laravel::input(fills = Employer)]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct UpdateEmployer {
    #[validate(required)]
    pub name: String,
    #[validate(required)]
    pub city: String,
    #[validate(required)]
    pub state: String,
    #[validate(date)]
    pub started_at: Sometimes<Option<Date>>,
    #[validate(date, after(started_at))]
    pub ended_at: Sometimes<Option<Date>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<EmployerData>>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    let desc = filters.desc();
    let mut query = subject
        .employers()
        .filter(filters.search.as_deref().map(Employer::search));

    query = match filters.order_by.as_deref() {
        Some("name") => {
            if desc {
                query.order_by(Employer::name.desc())
            } else {
                query.order_by(Employer::name)
            }
        }
        Some("city") => {
            if desc {
                query.order_by(Employer::city.desc())
            } else {
                query.order_by(Employer::city)
            }
        }
        Some("state") => {
            if desc {
                query.order_by(Employer::state.desc())
            } else {
                query.order_by(Employer::state)
            }
        }
        Some("started_at") => {
            if desc {
                query.order_by(Employer::started_at.desc())
            } else {
                query.order_by(Employer::started_at)
            }
        }
        Some("ended_at") => {
            if desc {
                query.order_by(Employer::ended_at.desc())
            } else {
                query.order_by(Employer::ended_at)
            }
        }
        _ => {
            if desc {
                query.order_by(Employer::name.desc())
            } else {
                query.order_by(Employer::name)
            }
        }
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    employer: Employer,
) -> laravel::Result<Json<EmployerData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(EmployerData::from(employer)))
}

pub async fn store(subject: Subject, Valid(form): Valid<StoreEmployer>) -> laravel::Result<Created<EmployerData>> {
    let created = EmployersService::upsert(EmployerInput {
        id: None,
        subject_id: Some(subject.id),
        name: form.name,
        city: Some(form.city),
        state: Some(form.state),
        started_at: form.started_at,
        ended_at: form.ended_at,
        highlights: None,
    })
    .await?;

    Ok(Created(EmployerData::from(created)))
}

pub async fn update(
    _subject: Subject,
    employer: Employer,
    Valid(form): Valid<UpdateEmployer>,
) -> laravel::Result<Json<EmployerData>> {
    let employer = EmployersService::upsert(EmployerInput {
        id: Some(employer.id),
        subject_id: employer.subject_id,
        name: form.name,
        city: Some(form.city),
        state: Some(form.state),
        started_at: match form.started_at {
            Sometimes::Present(started_at) => started_at,
            Sometimes::Missing => employer.started_at,
        },
        ended_at: match form.ended_at {
            Sometimes::Present(ended_at) => ended_at,
            Sometimes::Missing => employer.ended_at,
        },
        highlights: None,
    })
    .await?;

    Ok(Json(EmployerData::from(employer)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    employer: Employer,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::update, &subject).await?;

    EmployersService::delete(&employer).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
