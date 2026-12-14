use laravel::http::Created;
use laravel::prelude::*;
use laravel::validation::Sometimes;
use serde_json::json;

use crate::http::api_data::{ListQuery, Paginated, SkillData};
use crate::models::{Skill, Subject, SubjectPolicy, User};
use crate::services::skills::{SkillInput, SkillsService};

#[laravel::input]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct StoreSkill {
    #[validate(required)]
    pub name: String,
    pub category: Option<String>,
    #[validate(min_value(0), max_value(9999))]
    pub sort: Option<i64>,
}

#[laravel::input]
#[validate(authorize(SubjectPolicy::update, route("subject")))]
pub struct UpdateSkill {
    #[validate(required)]
    pub name: String,
    pub category: Sometimes<Option<String>>,
    #[validate(min_value(0), max_value(9999))]
    pub sort: Sometimes<Option<i64>>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    Query(filters): Query<ListQuery>,
) -> laravel::Result<Json<Paginated<SkillData>>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    let desc = filters.desc();
    let mut query = subject.skills().filter(filters.search.as_deref().map(Skill::search));

    query = match filters.order_by.as_deref() {
        Some("name") => {
            if desc {
                query.order_by(Skill::name.desc())
            } else {
                query.order_by(Skill::name)
            }
        }
        Some("category") => {
            if desc {
                query.order_by(Skill::category.desc())
            } else {
                query.order_by(Skill::category)
            }
        }
        _ => {
            if desc {
                query.order_by(Skill::sort.desc())
            } else {
                query.order_by(Skill::sort)
            }
        }
    };

    let paginator = query.paginate(filters.per_page()).await?.with_query_string();

    Ok(Json(Paginated::from_paginator(paginator)))
}

pub async fn show(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    skill: Skill,
) -> laravel::Result<Json<SkillData>> {
    user.authorize(SubjectPolicy::view, &subject).await?;

    Ok(Json(SkillData::from(skill)))
}

pub async fn store(subject: Subject, Valid(form): Valid<StoreSkill>) -> laravel::Result<Created<SkillData>> {
    let created = SkillsService::upsert(SkillInput {
        id: None,
        subject_id: Some(subject.id),
        name: form.name,
        category: form.category,
        sort: form.sort,
    })
    .await?;

    Ok(Created(SkillData::from(created)))
}

pub async fn update(
    _subject: Subject,
    skill: Skill,
    Valid(form): Valid<UpdateSkill>,
) -> laravel::Result<Json<SkillData>> {
    let skill = SkillsService::upsert(SkillInput {
        id: Some(skill.id),
        subject_id: skill.subject_id,
        name: form.name,
        category: match form.category {
            Sometimes::Present(category) => category,
            Sometimes::Missing => skill.category.clone(),
        },
        sort: match form.sort {
            Sometimes::Present(Some(sort)) => Some(sort),
            Sometimes::Present(None) => None,
            Sometimes::Missing => Some(skill.sort),
        },
    })
    .await?;

    Ok(Json(SkillData::from(skill)))
}

pub async fn destroy(
    Authenticated(user): Authenticated<User>,
    subject: Subject,
    skill: Skill,
) -> laravel::Result<Json<serde_json::Value>> {
    user.authorize(SubjectPolicy::update, &subject).await?;

    SkillsService::delete(&skill).await?;

    Ok(Json(json!({ "message": "Ok" })))
}
