use laravel::model::{create, update};
use laravel::str::Uuid;
use laravel::time::civil::Date;

use crate::models::{Employer, EmployerHighlight};

pub struct EmployerHighlightInput {
    pub id: Option<Uuid>,
    pub employer_id: Option<Uuid>,
    pub content: String,
    pub sort: Option<i64>,
}

pub struct EmployerInput {
    pub id: Option<Uuid>,
    pub subject_id: Option<Uuid>,
    pub name: String,
    pub city: Option<String>,
    pub state: Option<String>,
    pub started_at: Option<Date>,
    pub ended_at: Option<Date>,
    pub highlights: Option<Vec<EmployerHighlightInput>>,
}

pub struct EmployersService;

impl EmployersService {
    /// Create the employer, or update the one with `input.id` when it exists.
    /// When highlights are given, existing ones missing from the input are deleted.
    pub async fn upsert(input: EmployerInput) -> laravel::Result<Employer> {
        let highlights = input.highlights;

        let employer = match input.id {
            Some(id) if let Some(mut employer) = Employer::find(id).await? => {
                update!(employer {
                    subject_id: input.subject_id,
                    name: &input.name,
                    city: &input.city,
                    state: &input.state,
                    started_at: input.started_at,
                    ended_at: input.ended_at,
                })
                .await?;

                employer
            }
            _ => {
                create!(Employer {
                    subject_id: input.subject_id,
                    name: &input.name,
                    city: &input.city,
                    state: &input.state,
                    started_at: input.started_at,
                    ended_at: input.ended_at,
                })
                .await?
            }
        };

        if let Some(highlights) = highlights {
            Self::sync_highlights(&employer, highlights).await?;
        }

        Ok(employer)
    }

    /// Delete the employer's highlights, then the employer.
    pub async fn delete(employer: &Employer) -> laravel::Result<()> {
        for highlight in employer.highlights().get().await? {
            Self::delete_highlight(&highlight).await?;
        }

        employer.clone().delete().await
    }

    pub async fn upsert_highlight(input: EmployerHighlightInput) -> laravel::Result<EmployerHighlight> {
        let sort = input.sort.unwrap_or(9999);

        if let Some(mut highlight) = match input.id {
            Some(id) => EmployerHighlight::find(id).await?,
            None => None,
        } {
            update!(highlight {
                employer_id: input.employer_id,
                content: &input.content,
                sort,
            })
            .await?;

            return Ok(highlight);
        }

        create!(EmployerHighlight {
            employer_id: input.employer_id,
            content: &input.content,
            sort,
        })
        .await
    }

    pub async fn delete_highlight(highlight: &EmployerHighlight) -> laravel::Result<()> {
        highlight.clone().delete().await
    }

    async fn sync_highlights(employer: &Employer, highlights: Vec<EmployerHighlightInput>) -> laravel::Result<()> {
        let keep: Vec<Uuid> = highlights.iter().filter_map(|input| input.id).collect();

        for existing in employer.highlights().get().await? {
            if !keep.contains(&existing.id) {
                Self::delete_highlight(&existing).await?;
            }
        }

        for mut input in highlights {
            input.employer_id = Some(employer.id);
            Self::upsert_highlight(input).await?;
        }

        Ok(())
    }
}
