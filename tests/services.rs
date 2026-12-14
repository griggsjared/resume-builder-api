use app::http::guards::token_expiry;
use app::models::{ApiToken, Skill, Subject, SubjectHighlight, User, UserRole};
use app::services::access_tokens::AccessTokensService;
use app::services::educations::{EducationHighlightInput, EducationInput, EducationsService};
use app::services::employers::{EmployerHighlightInput, EmployerInput, EmployersService};
use app::services::skills::{SkillInput, SkillsService};
use app::services::subjects::{SubjectHighlightInput, SubjectInput, SubjectsService};
use app::services::users::{UserInput, UsersService};
use laravel::hash::Password;
use laravel::model::update;
use laravel::testing::prelude::*;
use laravel::time::civil::Date;

fn subject_input() -> SubjectInput {
    SubjectInput {
        id: None,
        user_id: None,
        first_name: "Test".to_owned(),
        last_name: Some("Subject".to_owned()),
        title: None,
        city: None,
        state: None,
        phone_number: None,
        email: Some("test@example.com".to_owned()),
        overview: None,
        highlights: None,
        skills: None,
        employers: None,
        education: None,
    }
}

fn skill_input(subject_id: Option<laravel::str::Uuid>) -> SkillInput {
    SkillInput {
        id: None,
        subject_id,
        name: "Rust".to_owned(),
        category: Some("Language".to_owned()),
        sort: None,
    }
}

fn date(value: &str) -> Date {
    value.parse().expect("test dates are valid")
}

#[laravel::test]
async fn subjects_service_creates_and_updates_a_subject(app: Application) -> laravel::Result<()> {
    let owner = User::factory().create().await?;

    let mut input = subject_input();
    input.user_id = Some(Some(owner.id));

    let subject = SubjectsService::upsert(input).await?;
    app.assert_model_exists(&subject).await;
    assert_eq!(subject.user_id, Some(owner.id));

    let mut input = subject_input();
    input.id = Some(subject.id);
    input.first_name = "Updated".to_owned();

    let updated = SubjectsService::upsert(input).await?;
    assert_eq!(updated.id, subject.id);
    assert_eq!(updated.first_name, "Updated");
    assert_eq!(
        updated.user_id,
        Some(owner.id),
        "omitting user_id leaves the owner unchanged"
    );
    app.assert_database_count("subjects", 1).await;

    Ok(())
}

#[laravel::test]
async fn subjects_service_syncs_nested_collections(app: Application) -> laravel::Result<()> {
    let mut input = subject_input();
    input.highlights = Some(vec![
        SubjectHighlightInput {
            id: None,
            subject_id: None,
            content: "One".to_owned(),
            sort: None,
        },
        SubjectHighlightInput {
            id: None,
            subject_id: None,
            content: "Two".to_owned(),
            sort: Some(2),
        },
    ]);
    input.skills = Some(vec![skill_input(None)]);
    input.employers = Some(vec![EmployerInput {
        id: None,
        subject_id: None,
        name: "Acme".to_owned(),
        city: Some("Test City".to_owned()),
        state: Some("Test State".to_owned()),
        started_at: Some(date("2020-01-01")),
        ended_at: None,
        highlights: Some(vec![EmployerHighlightInput {
            id: None,
            employer_id: None,
            content: "Did things".to_owned(),
            sort: None,
        }]),
    }]);
    input.education = Some(vec![EducationInput {
        id: None,
        subject_id: None,
        name: "State University".to_owned(),
        city: None,
        state: None,
        major_degree: Some("Computer Science".to_owned()),
        earned_major_degree: true,
        minor_degree: None,
        earned_minor_degree: false,
        started_at: Some(date("2016-09-01")),
        ended_at: Some(date("2020-05-01")),
        highlights: Some(vec![EducationHighlightInput {
            id: None,
            education_id: None,
            content: "Studied things".to_owned(),
            sort: None,
        }]),
    }]);

    let subject = SubjectsService::upsert(input).await?;

    app.assert_database_count("subject_highlights", 2).await;
    app.assert_database_count("skills", 1).await;
    app.assert_database_count("employers", 1).await;
    app.assert_database_count("employer_highlights", 1).await;
    app.assert_database_count("education", 1).await;
    app.assert_database_count("education_highlights", 1).await;

    let highlights = subject.highlights().get().await?;
    let kept = highlights
        .iter()
        .find(|highlight| highlight.content == "One")
        .expect("first highlight exists")
        .clone();
    assert_eq!(kept.sort, 9999, "a missing sort defaults to 9999");
    assert_eq!(kept.subject_id, Some(subject.id));

    let mut update = subject_input();
    update.id = Some(subject.id);
    update.highlights = Some(vec![SubjectHighlightInput {
        id: Some(kept.id),
        subject_id: None,
        content: "One (updated)".to_owned(),
        sort: Some(1),
    }]);
    update.skills = Some(vec![]);
    update.employers = Some(vec![]);
    update.education = Some(vec![]);

    SubjectsService::upsert(update).await?;

    app.assert_database_count("subject_highlights", 1).await;
    app.assert_database_empty("skills").await;
    app.assert_database_empty("employers").await;
    app.assert_database_empty("employer_highlights").await;
    app.assert_database_empty("education").await;
    app.assert_database_empty("education_highlights").await;

    let remaining = SubjectHighlight::find(kept.id)
        .await?
        .expect("kept highlight still exists");
    assert_eq!(remaining.content, "One (updated)");
    assert_eq!(remaining.sort, 1);

    Ok(())
}

#[laravel::test]
async fn subjects_service_delete_removes_the_subject_and_its_children(app: Application) -> laravel::Result<()> {
    let subject = Subject::factory()
        .has(Subject::highlights, app::models::SubjectHighlight::factory().count(1))
        .has(Subject::skills, Skill::factory().count(1))
        .has(
            Subject::employers,
            app::models::Employer::factory()
                .has(
                    app::models::Employer::highlights,
                    app::models::EmployerHighlight::factory().count(1),
                )
                .count(1),
        )
        .has(
            Subject::education,
            app::models::Education::factory()
                .has(
                    app::models::Education::highlights,
                    app::models::EducationHighlight::factory().count(1),
                )
                .count(1),
        )
        .create()
        .await?;

    SubjectsService::delete(&subject).await?;

    app.assert_model_missing(&subject).await;
    app.assert_database_empty("subject_highlights").await;
    app.assert_database_empty("skills").await;
    app.assert_database_empty("employers").await;
    app.assert_database_empty("employer_highlights").await;
    app.assert_database_empty("education").await;
    app.assert_database_empty("education_highlights").await;

    Ok(())
}

#[laravel::test]
async fn subjects_service_upserts_and_deletes_highlights(app: Application) -> laravel::Result<()> {
    let subject = Subject::factory().create().await?;

    let highlight = SubjectsService::upsert_highlight(SubjectHighlightInput {
        id: None,
        subject_id: Some(subject.id),
        content: "Content".to_owned(),
        sort: None,
    })
    .await?;

    assert_eq!(highlight.subject_id, Some(subject.id));
    assert_eq!(highlight.sort, 9999);

    let highlight = SubjectsService::upsert_highlight(SubjectHighlightInput {
        id: Some(highlight.id),
        subject_id: Some(subject.id),
        content: "Updated".to_owned(),
        sort: Some(3),
    })
    .await?;

    assert_eq!(highlight.content, "Updated");
    assert_eq!(highlight.sort, 3);
    app.assert_database_count("subject_highlights", 1).await;

    SubjectsService::delete_highlight(&highlight).await?;
    app.assert_model_missing(&highlight).await;

    Ok(())
}

#[laravel::test]
async fn skills_service_upserts_and_deletes_skills(app: Application) -> laravel::Result<()> {
    let subject = Subject::factory().create().await?;

    let skill = SkillsService::upsert(skill_input(Some(subject.id))).await?;
    assert_eq!(skill.subject_id, Some(subject.id));
    assert_eq!(skill.sort, 9999);

    let mut update = skill_input(Some(subject.id));
    update.id = Some(skill.id);
    update.name = "Rust (updated)".to_owned();
    update.sort = Some(7);

    let skill = SkillsService::upsert(update).await?;
    assert_eq!(skill.name, "Rust (updated)");
    app.assert_database_count("skills", 1).await;

    SkillsService::delete(&skill).await?;
    app.assert_model_missing(&skill).await;

    Ok(())
}

#[laravel::test]
async fn educations_service_upserts_dates_and_syncs_highlights(app: Application) -> laravel::Result<()> {
    let subject = Subject::factory().create().await?;

    let education = EducationsService::upsert(EducationInput {
        id: None,
        subject_id: Some(subject.id),
        name: "State University".to_owned(),
        city: Some("Test City".to_owned()),
        state: Some("Test State".to_owned()),
        major_degree: Some("Computer Science".to_owned()),
        earned_major_degree: true,
        minor_degree: None,
        earned_minor_degree: false,
        started_at: Some(date("2016-09-01")),
        ended_at: Some(date("2020-05-01")),
        highlights: Some(vec![EducationHighlightInput {
            id: None,
            education_id: None,
            content: "Studied".to_owned(),
            sort: None,
        }]),
    })
    .await?;

    assert_eq!(education.started_at, Some(date("2016-09-01")));
    assert_eq!(education.ended_at, Some(date("2020-05-01")));
    assert!(education.earned_major_degree);
    app.assert_database_count("education_highlights", 1).await;

    let update_input = EducationInput {
        id: Some(education.id),
        subject_id: Some(subject.id),
        name: "State University".to_owned(),
        city: None,
        state: None,
        major_degree: Some("Computer Science".to_owned()),
        earned_major_degree: true,
        minor_degree: None,
        earned_minor_degree: false,
        started_at: Some(date("2016-09-01")),
        ended_at: None,
        highlights: Some(vec![]),
    };

    let updated = EducationsService::upsert(update_input).await?;
    assert!(updated.is_current());
    app.assert_database_empty("education_highlights").await;

    EducationsService::delete(&updated).await?;
    app.assert_model_missing(&updated).await;

    Ok(())
}

#[laravel::test]
async fn employers_service_upserts_and_deletes_with_highlights(app: Application) -> laravel::Result<()> {
    let subject = Subject::factory().create().await?;

    let employer = EmployersService::upsert(EmployerInput {
        id: None,
        subject_id: Some(subject.id),
        name: "Acme".to_owned(),
        city: Some("Test City".to_owned()),
        state: Some("Test State".to_owned()),
        started_at: Some(date("2020-01-01")),
        ended_at: None,
        highlights: Some(vec![EmployerHighlightInput {
            id: None,
            employer_id: None,
            content: "Did things".to_owned(),
            sort: Some(1),
        }]),
    })
    .await?;

    assert!(employer.is_current());
    app.assert_database_count("employer_highlights", 1).await;

    EmployersService::delete(&employer).await?;
    app.assert_model_missing(&employer).await;
    app.assert_database_empty("employer_highlights").await;

    Ok(())
}

#[laravel::test]
async fn users_service_upsert_hashes_passwords_and_keeps_them_when_omitted(_app: Application) -> laravel::Result<()> {
    let user = UsersService::upsert(UserInput {
        id: None,
        email: "test@example.com".to_owned(),
        role: UserRole::Admin,
        password: Some(Password::from("password")),
    })
    .await?;

    assert_eq!(user.role, UserRole::Admin);
    assert!(!laravel::hash::check("wrong-password", &user.password).await);
    assert!(laravel::hash::check("password", &user.password).await);

    let user = UsersService::upsert(UserInput {
        id: Some(user.id),
        email: "new@example.com".to_owned(),
        role: UserRole::Basic,
        password: None,
    })
    .await?;

    assert_eq!(user.email, "new@example.com");
    assert_eq!(user.role, UserRole::Basic);
    assert!(
        laravel::hash::check("password", &user.password).await,
        "omitting the password keeps the old hash"
    );

    Ok(())
}

#[laravel::test]
async fn users_service_delete_removes_tokens_first(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let (token, _plain_text) = AccessTokensService::generate(&user, "test", None).await?;

    UsersService::delete(&user).await?;

    app.assert_model_missing(&user).await;
    app.assert_model_missing(&token).await;

    Ok(())
}

#[laravel::test]
async fn access_tokens_service_generates_and_refreshes_tokens(_app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let expires_at = token_expiry();

    let (token, plain_text) = AccessTokensService::generate(&user, "login-token", Some(expires_at)).await?;

    assert_eq!(token.tokenable_id, user.id);
    assert_eq!(token.name, "login-token");
    assert_eq!(
        token
            .expires_at
            .map(|stored| expires_at.diff_in_seconds(&stored).abs() <= 1),
        Some(true),
        "stored expiry matches the requested expiry"
    );
    assert!(plain_text.contains(&token.id.to_string()));

    let (refreshed, refreshed_plain_text) = AccessTokensService::refresh(&token)
        .await?
        .expect("an unexpired token refreshes");

    assert_ne!(refreshed.id, token.id);
    assert_eq!(refreshed.name, "login-token");
    assert!(refreshed_plain_text.contains(&refreshed.id.to_string()));
    assert_ne!(refreshed_plain_text, plain_text);

    let expired = ApiToken::find(token.id).await?.expect("old token still exists");
    assert!(expired.is_expired(), "refresh expires the old token");

    Ok(())
}

#[laravel::test]
async fn access_tokens_service_prunes_only_expired_tokens(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let past = laravel::now().minus(1.hours()).timestamp();
    let future = laravel::now().plus(1.hours()).timestamp();

    let (expired, _plain_text) = AccessTokensService::generate(&user, "expired", Some(past)).await?;
    let (unexpired, _plain_text) = AccessTokensService::generate(&user, "unexpired", Some(future)).await?;
    let (never_expires, _plain_text) = AccessTokensService::generate(&user, "never", None).await?;

    let deleted = AccessTokensService::prune_expired().await?;

    assert_eq!(deleted, 1);
    app.assert_model_missing(&expired).await;
    app.assert_model_exists(&unexpired).await;
    app.assert_model_exists(&never_expires).await;

    Ok(())
}

#[laravel::test]
async fn access_tokens_service_cannot_refresh_expired_or_never_expiring_tokens(
    app: Application,
) -> laravel::Result<()> {
    let user = User::factory().create().await?;

    let (never_expires, _plain_text) = AccessTokensService::generate(&user, "test", None).await?;
    assert!(AccessTokensService::refresh(&never_expires).await?.is_none());
    app.assert_model_exists(&never_expires).await;

    let (token, _plain_text) = AccessTokensService::generate(&user, "test", Some(token_expiry())).await?;
    let mut expired = token.clone();
    update!(expired {
        expires_at: laravel::now().minus(1.hours()).timestamp()
    })
    .await?;

    assert!(AccessTokensService::refresh(&expired).await?.is_none());

    AccessTokensService::delete(&token).await?;
    app.assert_model_missing(&token).await;

    Ok(())
}
