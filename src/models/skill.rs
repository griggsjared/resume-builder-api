use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;

use crate::models::Subject;

#[model]
pub struct Skill {
    pub id: Uuid,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub category: Option<String>,
    #[default]
    pub sort: i64,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub subject: BelongsTo<Option<Subject>>,
}

impl Skill {
    pub fn search(term: &str) -> Condition {
        Skill::name.contains(term) | Skill::category.contains(term)
    }
}

#[factory(Skill)]
pub struct SkillFactory;

impl SkillFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Skill> {
        create!(Skill {
            name: fake.word(),
            category: fake.pick(&["Cumque", "Occaecati", "Minus"]).to_owned(),
            sort: fake.number(1..=9999),
        })
    }

    pub fn uncategorized(self) -> Self {
        self.state(|skill, _| skill.category(None::<String>))
    }
}
