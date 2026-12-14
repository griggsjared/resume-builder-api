use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;

use crate::models::Employer;

#[model]
pub struct EmployerHighlight {
    pub id: Uuid,
    pub employer_id: Option<Uuid>,
    pub content: String,
    #[default]
    pub sort: i64,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub employer: BelongsTo<Option<Employer>>,
}

impl EmployerHighlight {
    pub fn search(term: &str) -> Condition {
        EmployerHighlight::content.contains(term)
    }
}

#[factory(EmployerHighlight)]
pub struct EmployerHighlightFactory;

impl EmployerHighlightFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<EmployerHighlight> {
        create!(EmployerHighlight {
            content: fake.paragraph(),
            sort: fake.number(1..=9999),
        })
    }
}
