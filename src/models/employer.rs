use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, HasMany, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;
use laravel::time::ToSpan;
use laravel::time::civil::Date;

use crate::models::{EmployerHighlight, Subject};

#[model]
pub struct Employer {
    pub id: Uuid,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub started_at: Option<Date>,
    pub ended_at: Option<Date>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub subject: BelongsTo<Option<Subject>>,
    #[has_many]
    pub highlights: HasMany<EmployerHighlight>,
}

impl Employer {
    pub fn is_current(&self) -> bool {
        self.ended_at.is_none()
    }

    pub fn search(term: &str) -> Condition {
        Employer::name.contains(term) | Employer::city.contains(term) | Employer::state.contains(term)
    }
}

#[factory(Employer)]
pub struct EmployerFactory;

impl EmployerFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Employer> {
        let started_at = fake.past_date(1825.days());
        let ended_at = fake.date_between(started_at, laravel::time::today());

        create!(Employer {
            name: fake.company(),
            city: fake.city(),
            state: fake.state(),
            started_at,
            ended_at,
        })
    }

    pub fn current(self) -> Self {
        self.state(|employer, _| employer.ended_at(None::<Date>))
    }
}
