use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, HasMany, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;
use laravel::time::ToSpan;
use laravel::time::civil::Date;

use crate::models::{EducationHighlight, Subject};

#[model(table = "education")]
pub struct Education {
    pub id: Uuid,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub major_degree: Option<String>,
    #[default]
    pub earned_major_degree: bool,
    pub minor_degree: Option<String>,
    #[default]
    pub earned_minor_degree: bool,
    pub started_at: Option<Date>,
    pub ended_at: Option<Date>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub subject: BelongsTo<Option<Subject>>,
    #[has_many]
    pub highlights: HasMany<EducationHighlight>,
}

impl Education {
    pub fn is_current(&self) -> bool {
        self.ended_at.is_none()
    }

    pub fn earned_major(&self) -> bool {
        self.major_degree.is_some()
    }

    pub fn earned_minor(&self) -> bool {
        self.minor_degree.is_some()
    }

    pub fn search(term: &str) -> Condition {
        Education::name.contains(term)
            | Education::city.contains(term)
            | Education::state.contains(term)
            | Education::major_degree.contains(term)
            | Education::minor_degree.contains(term)
    }
}

#[factory(Education)]
pub struct EducationFactory;

impl EducationFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Education> {
        let started_at = fake.past_date(1825.days());
        let ended_at = fake.date_between(started_at, laravel::time::today());

        create!(Education {
            name: fake.company(),
            city: fake.city(),
            state: fake.state(),
            major_degree: fake.word(),
            minor_degree: fake.word(),
            started_at,
            ended_at,
        })
    }

    pub fn current(self) -> Self {
        self.state(|education, _| education.ended_at(None::<Date>))
    }
}
