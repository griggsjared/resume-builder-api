use laravel::http::Created;
use laravel::prelude::*;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{HighlightData, ListQuery, Paginated};
use crate::models::{Education, EducationHighlight, Subject, SubjectPolicy, User};
use crate::services::educations::{EducationHighlightInput, EducationsService};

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
    education: Education,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<HighlightData>>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    let desc = filters.desc();
    let mut query = education
        .highlights()
        .filter(filters.search.as_deref().map(EducationHighlight::search));

    query = if desc {
        query.order_by(EducationHighlight::sort.desc())
    } else {
        query.order_by(EducationHighlight::sort)
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    _education: Education,
    highlight: EducationHighlight,
) -> laravel::Result<Json<HighlightData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(HighlightData::from(highlight)))
}

pub async fn store(
    _subject: Subject,
    education: Education,
    Valid(form): Valid<StoreHighlight>,
) -> laravel::Result<Created<HighlightData>> {
    let created = EducationsService::upsert_highlight(EducationHighlightInput {
        id: None,
        education_id: Some(education.id),
        content: form.content,
        sort: form.sort,
    })
    .await?;

    Ok(Created(HighlightData::from(created)))
}

pub async fn update(
    _subject: Subject,
    _education: Education,
    highlight: EducationHighlight,
    Valid(form): Valid<UpdateHighlight>,
) -> laravel::Result<Json<HighlightData>> {
    let highlight = EducationsService::upsert_highlight(EducationHighlightInput {
        id: Some(highlight.id),
        education_id: highlight.education_id,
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
    _education: Education,
    highlight: EducationHighlight,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::update, &subject).await?;

    EducationsService::delete_highlight(&highlight).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
