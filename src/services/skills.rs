use laravel::model::{create, update};
use laravel::str::Uuid;

use crate::models::Skill;

pub struct SkillInput {
    pub id: Option<Uuid>,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub category: Option<String>,
    pub sort: Option<i64>,
}

pub struct SkillsService;

impl SkillsService {
    /// Create the skill, or update the one with `input.id` when it exists.
    /// A missing sort defaults to 9999, matching the database default.
    pub async fn upsert(input: SkillInput) -> laravel::Result<Skill> {
        let sort = input.sort.unwrap_or(9999);

        if let Some(mut skill) = match input.id {
            Some(id) => Skill::find(id).await?,
            None => None,
        } {
            update!(skill {
                subject_id: input.subject_id,
                name: &input.name,
                category: input.category,
                sort,
            })
            .await?;

            return Ok(skill);
        }

        create!(Skill {
            subject_id: input.subject_id,
            name: &input.name,
            category: input.category,
            sort,
        })
        .await
    }

    pub async fn delete(skill: &Skill) -> laravel::Result<()> {
        skill.clone().delete().await
    }
}
