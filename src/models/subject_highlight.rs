use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;

use crate::models::Subject;

#[model]
pub struct SubjectHighlight {
    pub id: Uuid,
    pub subject_id: Option<Uuid>,
    pub content: String,
    #[default]
    pub sort: i64,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub subject: BelongsTo<Option<Subject>>,
}

impl SubjectHighlight {
    pub fn search(term: &str) -> Condition {
        SubjectHighlight::content.contains(term)
    }
}

#[factory(SubjectHighlight)]
pub struct SubjectHighlightFactory;

impl SubjectHighlightFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<SubjectHighlight> {
        create!(SubjectHighlight {
            content: fake.paragraph(),
            sort: fake.number(1..=9999),
        })
    }
}
