pub mod highlights;

use laravel::http::Created;
use laravel::prelude::*;
use laravel::time::civil::Date;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{EducationData, ListQuery, Paginated};
use crate::models::{Education, Subject, SubjectPolicy, User};
use crate::services::educations::{EducationInput, EducationsService};

#[laravel::input(fills = Education)]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct StoreEducation {
    #[validate(required, max_length(255))]
    pub name: String,
    #[validate(required, max_length(255))]
    pub city: String,
    #[validate(required, max_length(255))]
    pub state: String,
    #[validate(max_length(255))]
    pub major_degree: Option<String>,
    #[fill(skip)]
    pub earned_major_degree: Option<bool>,
    #[validate(max_length(255))]
    pub minor_degree: Option<String>,
    #[fill(skip)]
    pub earned_minor_degree: Option<bool>,
    #[validate(date)]
    pub started_at: Option<Date>,
    #[validate(date, after(started_at))]
    pub ended_at: Option<Date>,
}

#[laravel::input(fills = Education)]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct UpdateEducation {
    #[validate(required, max_length(255))]
    pub name: String,
    #[validate(required, max_length(255))]
    pub city: String,
    #[validate(required, max_length(255))]
    pub state: String,
    #[validate(max_length(255))]
    pub major_degree: Sometimes<Option<String>>,
    #[fill(skip)]
    pub earned_major_degree: Sometimes<Option<bool>>,
    #[validate(max_length(255))]
    pub minor_degree: Sometimes<Option<String>>,
    #[fill(skip)]
    pub earned_minor_degree: Sometimes<Option<bool>>,
    #[validate(date)]
    pub started_at: Sometimes<Option<Date>>,
    #[validate(date, after(started_at))]
    pub ended_at: Sometimes<Option<Date>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<EducationData>>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    let desc = filters.desc();
    let mut query = subject
        .education()
        .filter(filters.search.as_deref().map(Education::search));

    query = match filters.order_by.as_deref() {
        Some("name") => {
            if desc {
                query.order_by(Education::name.desc())
            } else {
                query.order_by(Education::name)
            }
        }
        Some("city") => {
            if desc {
                query.order_by(Education::city.desc())
            } else {
                query.order_by(Education::city)
            }
        }
        Some("state") => {
            if desc {
                query.order_by(Education::state.desc())
            } else {
                query.order_by(Education::state)
            }
        }
        Some("major_degree") => {
            if desc {
                query.order_by(Education::major_degree.desc())
            } else {
                query.order_by(Education::major_degree)
            }
        }
        Some("minor_degree") => {
            if desc {
                query.order_by(Education::minor_degree.desc())
            } else {
                query.order_by(Education::minor_degree)
            }
        }
        Some("started_at") => {
            if desc {
                query.order_by(Education::started_at.desc())
            } else {
                query.order_by(Education::started_at)
            }
        }
        Some("ended_at") => {
            if desc {
                query.order_by(Education::ended_at.desc())
            } else {
                query.order_by(Education::ended_at)
            }
        }
        _ => {
            if desc {
                query.order_by(Education::name.desc())
            } else {
                query.order_by(Education::name)
            }
        }
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    education: Education,
) -> laravel::Result<Json<EducationData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(EducationData::from(education)))
}

pub async fn store(subject: Subject, Valid(form): Valid<StoreEducation>) -> laravel::Result<Created<EducationData>> {
    let created = EducationsService::upsert(EducationInput {
        id: None,
        subject_id: Some(subject.id),
        name: form.name,
        city: Some(form.city),
        state: Some(form.state),
        major_degree: form.major_degree,
        earned_major_degree: form.earned_major_degree.unwrap_or(false),
        minor_degree: form.minor_degree,
        earned_minor_degree: form.earned_minor_degree.unwrap_or(false),
        started_at: form.started_at,
        ended_at: form.ended_at,
        highlights: None,
    })
    .await?;

    Ok(Created(EducationData::from(created)))
}

pub async fn update(
    _subject: Subject,
    education: Education,
    Valid(form): Valid<UpdateEducation>,
) -> laravel::Result<Json<EducationData>> {
    let education = EducationsService::upsert(EducationInput {
        id: Some(education.id),
        subject_id: education.subject_id,
        name: form.name,
        city: Some(form.city),
        state: Some(form.state),
        major_degree: match form.major_degree {
            Sometimes::Present(value) => value,
            Sometimes::Missing => education.major_degree.clone(),
        },
        earned_major_degree: education.earned_major_degree,
        minor_degree: match form.minor_degree {
            Sometimes::Present(value) => value,
            Sometimes::Missing => education.minor_degree.clone(),
        },
        earned_minor_degree: education.earned_minor_degree,
        started_at: match form.started_at {
            Sometimes::Present(value) => value,
            Sometimes::Missing => education.started_at,
        },
        ended_at: match form.ended_at {
            Sometimes::Present(value) => value,
            Sometimes::Missing => education.ended_at,
        },
        highlights: None,
    })
    .await?;

    Ok(Json(EducationData::from(education)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    education: Education,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::update, &subject).await?;

    EducationsService::delete(&education).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
