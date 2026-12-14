use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;

use crate::models::Education;

#[model]
pub struct EducationHighlight {
    pub id: Uuid,
    pub education_id: Option<Uuid>,
    pub content: String,
    #[default]
    pub sort: i64,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub education: BelongsTo<Option<Education>>,
}

impl EducationHighlight {
    pub fn search(term: &str) -> Condition {
        EducationHighlight::content.contains(term)
    }
}

#[factory(EducationHighlight)]
pub struct EducationHighlightFactory;

impl EducationHighlightFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<EducationHighlight> {
        create!(EducationHighlight {
            content: fake.paragraph(),
            sort: fake.number(1..=9999),
        })
    }
}
