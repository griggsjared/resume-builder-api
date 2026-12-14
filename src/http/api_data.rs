use laravel::pagination::Paginator;
use laravel::time::Dates;
use laravel::time::civil::Date;
use serde::Serialize;

use crate::models::{
    ApiToken, Education, EducationHighlight, Employer, EmployerHighlight, Skill, Subject, SubjectHighlight, User,
};

#[laravel::query]
pub struct ListQuery {
    pub search: Option<String>,
    pub order: Option<String>,
    pub order_by: Option<String>,
    pub per_page: Option<u64>,
}

impl ListQuery {
    pub fn per_page(&self) -> u64 {
        self.per_page.unwrap_or(20).max(1)
    }

    pub fn desc(&self) -> bool {
        self.order.as_deref() == Some("desc")
    }
}

#[derive(Serialize)]
pub struct Paginated<T> {
    pub total_items: u64,
    pub total_pages: u64,
    pub previous_page_url: Option<String>,
    pub next_page_url: Option<String>,
    pub items: Vec<T>,
}

impl<U> Paginated<U> {
    pub fn from_paginator<T>(paginator: Paginator<T>) -> Self
    where
        U: From<T>,
    {
        Self {
            total_items: paginator.total(),
            total_pages: paginator.last_page(),
            previous_page_url: paginator.previous_page_url(),
            next_page_url: paginator.next_page_url(),
            items: paginator.into_items().into_iter().map(U::from).collect(),
        }
    }
}

#[derive(Serialize)]
pub struct AccessTokenData {
    pub access_token: String,
    pub expires_in: i64,
    #[serde(rename = "type")]
    pub type_: &'static str,
}

impl AccessTokenData {
    pub fn from_token(token: &ApiToken, plain_text: &str) -> Self {
        Self {
            access_token: secret_from(plain_text),
            expires_in: token.expires_in(),
            type_: "bearer",
        }
    }
}

fn secret_from(plain_text: &str) -> String {
    match plain_text.rsplit_once('|') {
        Some((_id, secret)) => secret.to_owned(),
        None => plain_text.to_owned(),
    }
}

#[derive(Serialize)]
pub struct UserRoleData {
    pub value: String,
    pub label: String,
}

#[derive(Serialize)]
pub struct UserData {
    pub id: String,
    pub email: String,
    pub role: UserRoleData,
}

impl From<&User> for UserData {
    fn from(user: &User) -> Self {
        Self {
            id: user.id.to_string(),
            email: user.email.clone(),
            role: UserRoleData {
                value: user.role.value().to_owned(),
                label: user.role.label().to_owned(),
            },
        }
    }
}

impl From<User> for UserData {
    fn from(user: User) -> Self {
        Self::from(&user)
    }
}

#[derive(Serialize)]
pub struct SubjectData {
    pub id: String,
    pub first_name: String,
    pub last_name: Option<String>,
    pub title: Option<String>,
    pub city: Option<String>,
    pub state: Option<String>,
    pub phone_number: Option<String>,
    pub email: Option<String>,
    pub overview: Option<String>,
}

impl From<&Subject> for SubjectData {
    fn from(subject: &Subject) -> Self {
        Self {
            id: subject.id.to_string(),
            first_name: subject.first_name.clone(),
            last_name: subject.last_name.clone(),
            title: subject.title.clone(),
            city: subject.city.clone(),
            state: subject.state.clone(),
            phone_number: subject.phone_number.clone(),
            email: subject.email.clone(),
            overview: subject.overview.clone(),
        }
    }
}

impl From<Subject> for SubjectData {
    fn from(subject: Subject) -> Self {
        Self::from(&subject)
    }
}

#[derive(Serialize)]
pub struct SkillData {
    pub id: String,
    pub name: String,
    pub category: Option<String>,
    pub sort: i64,
}

impl From<&Skill> for SkillData {
    fn from(skill: &Skill) -> Self {
        Self {
            id: skill.id.to_string(),
            name: skill.name.clone(),
            category: skill.category.clone(),
            sort: skill.sort,
        }
    }
}

impl From<Skill> for SkillData {
    fn from(skill: Skill) -> Self {
        Self::from(&skill)
    }
}

#[derive(Serialize)]
pub struct HighlightData {
    pub id: String,
    pub content: String,
    pub sort: i64,
}

impl From<&SubjectHighlight> for HighlightData {
    fn from(highlight: &SubjectHighlight) -> Self {
        Self {
            id: highlight.id.to_string(),
            content: highlight.content.clone(),
            sort: highlight.sort,
        }
    }
}

impl From<SubjectHighlight> for HighlightData {
    fn from(highlight: SubjectHighlight) -> Self {
        Self::from(&highlight)
    }
}

impl From<&EmployerHighlight> for HighlightData {
    fn from(highlight: &EmployerHighlight) -> Self {
        Self {
            id: highlight.id.to_string(),
            content: highlight.content.clone(),
            sort: highlight.sort,
        }
    }
}

impl From<EmployerHighlight> for HighlightData {
    fn from(highlight: EmployerHighlight) -> Self {
        Self::from(&highlight)
    }
}

impl From<&EducationHighlight> for HighlightData {
    fn from(highlight: &EducationHighlight) -> Self {
        Self {
            id: highlight.id.to_string(),
            content: highlight.content.clone(),
            sort: highlight.sort,
        }
    }
}

impl From<EducationHighlight> for HighlightData {
    fn from(highlight: EducationHighlight) -> Self {
        Self::from(&highlight)
    }
}

fn date_at_midnight(date: Option<Date>) -> Option<String> {
    date.map(|date| format!("{}T00:00:00+00:00", date.format("%Y-%m-%d")))
}

#[derive(Serialize)]
pub struct EmployerData {
    pub id: String,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub started_at: Option<String>,
    pub ended_at: Option<String>,
    pub is_current: bool,
}

impl From<&Employer> for EmployerData {
    fn from(employer: &Employer) -> Self {
        Self {
            id: employer.id.to_string(),
            name: employer.name.clone(),
            city: employer.city.clone(),
            state: employer.state.clone(),
            started_at: date_at_midnight(employer.started_at),
            ended_at: date_at_midnight(employer.ended_at),
            is_current: employer.is_current(),
        }
    }
}

impl From<Employer> for EmployerData {
    fn from(employer: Employer) -> Self {
        Self::from(&employer)
    }
}

#[derive(Serialize)]
pub struct EducationData {
    pub id: String,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub major_degree: Option<String>,
    pub earned_major_degree: bool,
    pub minor_degree: Option<String>,
    pub earned_minor_degree: bool,
    pub started_at: Option<String>,
    pub ended_at: Option<String>,
    pub is_current: bool,
}

impl From<&Education> for EducationData {
    fn from(education: &Education) -> Self {
        Self {
            id: education.id.to_string(),
            name: education.name.clone(),
            city: education.city.clone(),
            state: education.state.clone(),
            major_degree: education.major_degree.clone(),
            earned_major_degree: education.earned_major(),
            minor_degree: education.minor_degree.clone(),
            earned_minor_degree: education.earned_minor(),
            started_at: date_at_midnight(education.started_at),
            ended_at: date_at_midnight(education.ended_at),
            is_current: education.is_current(),
        }
    }
}

impl From<Education> for EducationData {
    fn from(education: Education) -> Self {
        Self::from(&education)
    }
}
