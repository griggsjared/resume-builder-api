use laravel::auth::policy;
use laravel::db::Condition;
use laravel::model::{BelongsTo, Faker, HasMany, IntoCreate, create, factory, model};
use laravel::str::Uuid;
use laravel::time::Timestamp;

use crate::models::{Education, Employer, Skill, SubjectHighlight, User};

#[model]
pub struct Subject {
    pub id: Uuid,
    pub user_id: Option<Uuid>,
    pub first_name: String,
    pub last_name: Option<String>,
    pub title: Option<String>,
    pub city: Option<String>,
    pub state: Option<String>,
    pub phone_number: Option<String>,
    pub email: Option<String>,
    pub overview: Option<String>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub user: BelongsTo<Option<User>>,
    #[has_many]
    pub highlights: HasMany<SubjectHighlight>,
    #[has_many]
    pub skills: HasMany<Skill>,
    #[has_many]
    pub employers: HasMany<Employer>,
    #[has_many]
    pub education: HasMany<Education>,
}

impl Subject {
    pub fn full_name(&self) -> String {
        match &self.last_name {
            Some(last_name) => format!("{} {}", self.first_name, last_name),
            None => self.first_name.clone(),
        }
    }

    pub fn authorized(user: &User) -> Option<Condition> {
        if user.is_admin() {
            None
        } else {
            Some(Subject::user_id.eq(user.id))
        }
    }

    pub fn search(term: &str) -> Condition {
        Subject::first_name.contains(term)
            | Subject::last_name.contains(term)
            | Subject::title.contains(term)
            | Subject::email.contains(term)
            | Subject::phone_number.contains(term)
            | Subject::city.contains(term)
            | Subject::state.contains(term)
            | Subject::overview.contains(term)
    }
}

pub struct SubjectPolicy;

#[policy]
impl SubjectPolicy {
    pub fn view_any(_user: &User) -> bool {
        true
    }

    pub fn view(user: &User, subject: &Subject) -> bool {
        user.is_admin() || subject.user_id == Some(user.id)
    }

    pub fn create(_user: &User) -> bool {
        true
    }

    pub fn update(user: &User, subject: &Subject) -> bool {
        user.is_admin() || subject.user_id == Some(user.id)
    }

    pub fn delete(user: &User, subject: &Subject) -> bool {
        user.is_admin() || subject.user_id == Some(user.id)
    }

    pub fn assign_user(user: &User) -> bool {
        user.is_admin()
    }
}

#[factory(Subject)]
pub struct SubjectFactory;

impl SubjectFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Subject> {
        create!(Subject {
            first_name: fake.first_name(),
            last_name: fake.last_name(),
            title: fake.word(),
            email: fake.unique().email(),
            phone_number: fake.phone_number(),
            city: fake.city(),
            state: fake.state(),
            overview: fake.paragraph(),
        })
    }
}
