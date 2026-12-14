use laravel::http::Created;
use laravel::prelude::*;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{HighlightData, ListQuery, Paginated};
use crate::models::{Employer, EmployerHighlight, Subject, SubjectPolicy, User};
use crate::services::employers::{EmployerHighlightInput, EmployersService};

#[laravel::input]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct StoreHighlight {
    #[validate(required)]
    pub content: String,
    #[validate(min_value(0), max_value(9999))]
    pub sort: Option<i64>,
}

#[laravel::input]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct UpdateHighlight {
    #[validate(required)]
    pub content: String,
    #[validate(min_value(0), max_value(9999))]
    pub sort: Sometimes<Option<i64>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    employer: Employer,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<HighlightData>>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    let desc = filters.desc();
    let mut query = employer
        .highlights()
        .filter(filters.search.as_deref().map(EmployerHighlight::search));

    query = if desc {
        query.order_by(EmployerHighlight::sort.desc())
    } else {
        query.order_by(EmployerHighlight::sort)
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    _employer: Employer,
    highlight: EmployerHighlight,
) -> laravel::Result<Json<HighlightData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(HighlightData::from(highlight)))
}

pub async fn store(
    _subject: Subject,
    employer: Employer,
    Valid(form): Valid<StoreHighlight>,
) -> laravel::Result<Created<HighlightData>> {
    let created = EmployersService::upsert_highlight(EmployerHighlightInput {
        id: None,
        employer_id: Some(employer.id),
        content: form.content,
        sort: form.sort,
    })
    .await?;

    Ok(Created(HighlightData::from(created)))
}

pub async fn update(
    _subject: Subject,
    _employer: Employer,
    highlight: EmployerHighlight,
    Valid(form): Valid<UpdateHighlight>,
) -> laravel::Result<Json<HighlightData>> {
    let highlight = EmployersService::upsert_highlight(EmployerHighlightInput {
        id: Some(highlight.id),
        employer_id: highlight.employer_id,
        content: form.content,
        sort: match form.sort {
            Sometimes::Present(Some(sort)) => Some(sort),
            Sometimes::Present(None) => None,
            Sometimes::Missing => Some(highlight.sort),
        },
    })
    .await?;

    Ok(Json(HighlightData::from(highlight)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    _employer: Employer,
    highlight: EmployerHighlight,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::update, &subject).await?;

    EmployersService::delete_highlight(&highlight).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
