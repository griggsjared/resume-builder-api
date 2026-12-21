package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2019_12_14_000001_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2022_07_17_015041_create_subjects_table", Run: createSubjectsTable},
	{Name: "2022_07_17_015437_create_skills_table", Run: createSkillsTable},
	{Name: "2022_07_17_015450_create_subject_highlights_table", Run: createSubjectHighlightsTable},
	{Name: "2022_07_17_015515_create_employers_table", Run: createEmployersTable},
	{Name: "2022_07_17_015525_create_employer_highlights_table", Run: createEmployerHighlightsTable},
	{Name: "2023_09_12_142302_create_education_table", Run: createEducationTable},
	{Name: "2023_09_12_142357_create_education_highlights_table", Run: createEducationHighlightsTable},
}
