use laravel::model::{create, update};
use laravel::str::Uuid;
use laravel::time::civil::Date;

use crate::models::{Education, EducationHighlight};

pub struct EducationHighlightInput {
    pub id: Option<Uuid>,
    pub education_id: Option<Uuid>,
    pub content: String,
    pub sort: Option<i64>,
}

pub struct EducationInput {
    pub id: Option<Uuid>,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub major_degree: Option<String>,
    pub earned_major_degree: bool,
    pub minor_degree: Option<String>,
    pub earned_minor_degree: bool,
    pub started_at: Option<Date>,
    pub ended_at: Option<Date>,
    pub highlights: Option<Vec<EducationHighlightInput>>,
}

pub struct EducationsService;

impl EducationsService {
    /// Create the education, or update the one with `input.id` when it exists.
    /// When highlights are given, existing ones missing from the input are deleted.
    pub async fn upsert(input: EducationInput) -> laravel::Result<Education> {
        let highlights = input.highlights;

        let education = match input.id {
            Some(id) if let Some(mut education) = Education::find(id).await? => {
                update!(education {
                    subject_id: input.subject_id,
                    name: &input.name,
                    city: &input.city,
                    state: &input.state,
                    major_degree: &input.major_degree,
                    earned_major_degree: input.earned_major_degree,
                    minor_degree: &input.minor_degree,
                    earned_minor_degree: input.earned_minor_degree,
                    started_at: input.started_at,
                    ended_at: input.ended_at,
                })
                .await?;

                education
            }
            _ => {
                create!(Education {
                    subject_id: input.subject_id,
                    name: &input.name,
                    city: &input.city,
                    state: &input.state,
                    major_degree: &input.major_degree,
                    earned_major_degree: input.earned_major_degree,
                    minor_degree: &input.minor_degree,
                    earned_minor_degree: input.earned_minor_degree,
                    started_at: input.started_at,
                    ended_at: input.ended_at,
                })
                .await?
            }
        };

        if let Some(highlights) = highlights {
            Self::sync_highlights(&education, highlights).await?;
        }

        Ok(education)
    }

    /// Delete the education's highlights, then the education.
    pub async fn delete(education: &Education) -> laravel::Result<()> {
        for highlight in education.highlights().get().await? {
            Self::delete_highlight(&highlight).await?;
        }

        education.clone().delete().await
    }

    pub async fn upsert_highlight(input: EducationHighlightInput) -> laravel::Result<EducationHighlight> {
        let sort = input.sort.unwrap_or(9999);

        if let Some(mut highlight) = match input.id {
            Some(id) => EducationHighlight::find(id).await?,
            None => None,
        } {
            update!(highlight {
                education_id: input.education_id,
                content: &input.content,
                sort,
            })
            .await?;

            return Ok(highlight);
        }

        create!(EducationHighlight {
            education_id: input.education_id,
            content: &input.content,
            sort,
        })
        .await
    }

    pub async fn delete_highlight(highlight: &EducationHighlight) -> laravel::Result<()> {
        highlight.clone().delete().await
    }

    async fn sync_highlights(education: &Education, highlights: Vec<EducationHighlightInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = highlights.iter().filter_map(|input| input.id).collect();

        for existing in education.highlights().get().await? {
            if !keep.contains(&existing.id) {
                Self::delete_highlight(&existing).await?;
            }
        }

        for mut input in highlights {
            input.education_id = Some(education.id);
            Self::upsert_highlight(input).await?;
        }

        Ok(())
    }
}
