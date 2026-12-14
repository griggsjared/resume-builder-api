use laravel::db::seeder;
use laravel::model::create;

use crate::http::guards::issue_token;
use crate::models::{
    Education, EducationHighlight, Employer, EmployerHighlight, Skill, Subject, SubjectHighlight, User,
};

#[seeder(default, without_events)]
pub async fn database() -> laravel::Result<()> {
    let email = "test@example.com";
    let password = "P@ssw0rd";

    let user = create!(User::factory().admin() {
        email,
        password,
    })
    .await?;

    let (_token, plain_text_token) = issue_token(&user, "test-token", None).await?;

    println!("Test user created:");
    println!("Email: {email}");
    println!("Password: {password}");
    println!("Access Token: {plain_text_token}");
    println!("Warning: this seeded token never expires. Development only — never seed this in production.");

    User::factory()
        .basic()
        .count(10)
        .has(
            User::subjects,
            Subject::factory()
                .count(2)
                .has(Subject::highlights, SubjectHighlight::factory().count(2))
                .has(Subject::skills, Skill::factory().count(3))
                .has(
                    Subject::employers,
                    Employer::factory()
                        .count(3)
                        .has(Employer::highlights, EmployerHighlight::factory().count(2)),
                )
                .has(
                    Subject::education,
                    Education::factory()
                        .count(3)
                        .has(Education::highlights, EducationHighlight::factory().count(2)),
                ),
        )
        .create()
        .await?;

    Ok(())
}
