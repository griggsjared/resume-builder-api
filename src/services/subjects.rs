use laravel::model::{create, update};
use laravel::str::Uuid;

use crate::models::{Subject, SubjectHighlight};
use crate::services::educations::{EducationInput, EducationsService};
use crate::services::employers::{EmployerInput, EmployersService};
use crate::services::skills::{SkillInput, SkillsService};

pub struct SubjectHighlightInput {
    pub id: Option<Uuid>,
    pub subject_id: Option<Uuid>,
    pub content: String,
    pub sort: Option<i64>,
}

pub struct SubjectInput {
    pub id: Option<Uuid>,
    /// `Some` sets the owner (which may be cleared with `Some(None)`); `None` leaves it unchanged.
    pub user_id: Option<Option<Uuid>>,
    pub first_name: String,
    pub last_name: Option<String>,
    pub title: Option<String>,
    pub city: Option<String>,
    pub state: Option<String>,
    pub phone_number: Option<String>,
    pub email: Option<String>,
    pub overview: Option<String>,
    pub highlights: Option<Vec<SubjectHighlightInput>>,
    pub skills: Option<Vec<SkillInput>>,
    pub employers: Option<Vec<EmployerInput>>,
    pub education: Option<Vec<EducationInput>>,
}

pub struct SubjectsService;

impl SubjectsService {
    /// Create the subject, or update the one with `input.id` when it exists.
    /// Each nested collection, when given, replaces the subject's current one:
    /// records missing from the input are deleted and the rest are upserted.
    pub async fn upsert(input: SubjectInput) -> laravel::Result<Subject> {
        let highlights = input.highlights;
        let skills = input.skills;
        let employers = input.employers;
        let education = input.education;

        let subject = match input.id {
            Some(id) if let Some(mut subject) = Subject::find(id).await? => {
                match input.user_id {
                    Some(user_id) => {
                        update!(subject {
                            user_id,
                            first_name: &input.first_name,
                            last_name: &input.last_name,
                            title: &input.title,
                            city: &input.city,
                            state: &input.state,
                            phone_number: &input.phone_number,
                            email: &input.email,
                            overview: &input.overview,
                        })
                        .await?;
                    }
                    None => {
                        update!(subject {
                            first_name: &input.first_name,
                            last_name: &input.last_name,
                            title: &input.title,
                            city: &input.city,
                            state: &input.state,
                            phone_number: &input.phone_number,
                            email: &input.email,
                            overview: &input.overview,
                        })
                        .await?;
                    }
                }

                subject
            }
            _ => {
                create!(Subject {
                    user_id: input.user_id.flatten(),
                    first_name: &input.first_name,
                    last_name: &input.last_name,
                    title: &input.title,
                    city: &input.city,
                    state: &input.state,
                    phone_number: &input.phone_number,
                    email: &input.email,
                    overview: &input.overview,
                })
                .await?
            }
        };

        if let Some(highlights) = highlights {
            Self::sync_highlights(&subject, highlights).await?;
        }

        if let Some(skills) = skills {
            Self::sync_skills(&subject, skills).await?;
        }

        if let Some(employers) = employers {
            Self::sync_employers(&subject, employers).await?;
        }

        if let Some(education) = education {
            Self::sync_educations(&subject, education).await?;
        }

        Ok(subject)
    }

    /// Delete the subject's highlights, skills, employers, and education (with
    /// their highlights), then the subject.
    pub async fn delete(subject: &Subject) -> laravel::Result<()> {
        for highlight in subject.highlights().get().await? {
            Self::delete_highlight(&highlight).await?;
        }

        for skill in subject.skills().get().await? {
            SkillsService::delete(&skill).await?;
        }

        for employer in subject.employers().get().await? {
            EmployersService::delete(&employer).await?;
        }

        for education in subject.education().get().await? {
            EducationsService::delete(&education).await?;
        }

        subject.clone().delete().await
    }

    pub async fn upsert_highlight(input: SubjectHighlightInput) -> laravel::Result<SubjectHighlight> {
        let sort = input.sort.unwrap_or(9999);

        if let Some(mut highlight) = match input.id {
            Some(id) => SubjectHighlight::find(id).await?,
            None => None,
        } {
            update!(highlight {
                subject_id: input.subject_id,
                content: &input.content,
                sort,
            })
            .await?;

            return Ok(highlight);
        }

        create!(SubjectHighlight {
            subject_id: input.subject_id,
            content: &input.content,
            sort,
        })
        .await
    }

    pub async fn delete_highlight(highlight: &SubjectHighlight) -> laravel::Result<()> {
        highlight.clone().delete().await
    }

    async fn sync_highlights(subject: &Subject, highlights: Vec<SubjectHighlightInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = highlights.iter().filter_map(|input| input.id).collect();

        for existing in subject.highlights().get().await? {
            if !keep.contains(&existing.id) {
                Self::delete_highlight(&existing).await?;
            }
        }

        for mut input in highlights {
            input.subject_id = Some(subject.id);
            Self::upsert_highlight(input).await?;
        }

        Ok(())
    }

    async fn sync_skills(subject: &Subject, skills: Vec<SkillInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = skills.iter().filter_map(|input| input.id).collect();

        for existing in subject.skills().get().await? {
            if !keep.contains(&existing.id) {
                SkillsService::delete(&existing).await?;
            }
        }

        for mut input in skills {
            input.subject_id = Some(subject.id);
            SkillsService::upsert(input).await?;
        }

        Ok(())
    }

    async fn sync_employers(subject: &Subject, employers: Vec<EmployerInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = employers.iter().filter_map(|input| input.id).collect();

        for existing in subject.employers().get().await? {
            if !keep.contains(&existing.id) {
                EmployersService::delete(&existing).await?;
            }
        }

        for mut input in employers {
            input.subject_id = Some(subject.id);
            EmployersService::upsert(input).await?;
        }

        Ok(())
    }

    async fn sync_educations(subject: &Subject, education: Vec<EducationInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = education.iter().filter_map(|input| input.id).collect();

        for existing in subject.education().get().await? {
            if !keep.contains(&existing.id) {
                EducationsService::delete(&existing).await?;
            }
        }

        for mut input in education {
            input.subject_id = Some(subject.id);
            EducationsService::upsert(input).await?;
        }

        Ok(())
    }
}
