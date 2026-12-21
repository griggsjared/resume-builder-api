package apidata

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/pagination"

	"app/apitokens"
	"app/models"
)

type ListQuery struct {
	Search  *string `json:"search"`
	Order   *string `json:"order"`
	OrderBy *string `json:"order_by"`
	PerPage *int64  `json:"per_page"`
}

func (q ListQuery) PerPageValue() int {
	if q.PerPage == nil {
		return 20
	}

	if *q.PerPage < 1 {
		return 1
	}

	return int(*q.PerPage)
}

func (q ListQuery) Desc() bool {
	return q.Order != nil && *q.Order == "desc"
}

func (q ListQuery) SearchTerm() string {
	if q.Search == nil {
		return ""
	}

	return *q.Search
}

func (q ListQuery) OrderByValue() string {
	if q.OrderBy == nil {
		return ""
	}

	return *q.OrderBy
}

type Paginated[T any] struct {
	TotalItems      int     `json:"total_items"`
	TotalPages      int     `json:"total_pages"`
	PreviousPageURL *string `json:"previous_page_url"`
	NextPageURL     *string `json:"next_page_url"`
	Items           []T     `json:"items"`
}

func PaginatedFrom[T any](paginator *pagination.Paginator[T]) Paginated[T] {
	items := paginator.Items()
	if items == nil {
		items = []T{}
	}

	return Paginated[T]{
		TotalItems:      paginator.Total(),
		TotalPages:      paginator.LastPage(),
		PreviousPageURL: stringPtrOrNil(paginator.PreviousPageURL()),
		NextPageURL:     stringPtrOrNil(paginator.NextPageURL()),
		Items:           items,
	}
}

func stringPtrOrNil(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

type AccessTokenData struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	Type        string `json:"type"`
}

func AccessTokenDataFrom(ctx context.Context, token *models.ApiToken, plainText string) AccessTokenData {
	return AccessTokenData{
		AccessToken: apitokens.SecretFrom(plainText),
		ExpiresIn:   token.ExpiresIn(ctx),
		Type:        "bearer",
	}
}

type UserRoleData struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type UserData struct {
	ID    string       `json:"id"`
	Email string       `json:"email"`
	Role  UserRoleData `json:"role"`
}

func UserDataFrom(user *models.User) UserData {
	return UserData{
		ID:    user.ID.String(),
		Email: user.Email,
		Role:  UserRoleData{Value: user.Role.Value(), Label: user.Role.Label()},
	}
}

type SubjectData struct {
	ID          string  `json:"id"`
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Title       *string `json:"title"`
	City        *string `json:"city"`
	State       *string `json:"state"`
	PhoneNumber *string `json:"phone_number"`
	Email       *string `json:"email"`
	Overview    *string `json:"overview"`
}

func SubjectDataFrom(subject *models.Subject) SubjectData {
	return SubjectData{
		ID:          subject.ID.String(),
		FirstName:   subject.FirstName,
		LastName:    subject.LastName,
		Title:       subject.Title,
		City:        subject.City,
		State:       subject.State,
		PhoneNumber: subject.PhoneNumber,
		Email:       subject.Email,
		Overview:    subject.Overview,
	}
}

type SkillData struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category *string `json:"category"`
	Sort     int64   `json:"sort"`
}

func SkillDataFrom(skill *models.Skill) SkillData {
	return SkillData{ID: skill.ID.String(), Name: skill.Name, Category: skill.Category, Sort: skill.Sort}
}

type HighlightData struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Sort    int64  `json:"sort"`
}

func SubjectHighlightDataFrom(highlight *models.SubjectHighlight) HighlightData {
	return HighlightData{ID: highlight.ID.String(), Content: highlight.Content, Sort: highlight.Sort}
}

func EmployerHighlightDataFrom(highlight *models.EmployerHighlight) HighlightData {
	return HighlightData{ID: highlight.ID.String(), Content: highlight.Content, Sort: highlight.Sort}
}

func EducationHighlightDataFrom(highlight *models.EducationHighlight) HighlightData {
	return HighlightData{ID: highlight.ID.String(), Content: highlight.Content, Sort: highlight.Sort}
}

func dateAtMidnight(value *date.Date) *string {
	if value == nil {
		return nil
	}

	formatted := value.String() + "T00:00:00+00:00"

	return &formatted
}

type EmployerData struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	City      *string `json:"city"`
	State     *string `json:"state"`
	StartedAt *string `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	IsCurrent bool    `json:"is_current"`
}

func EmployerDataFrom(employer *models.Employer) EmployerData {
	return EmployerData{
		ID:        employer.ID.String(),
		Name:      employer.Name,
		City:      employer.City,
		State:     employer.State,
		StartedAt: dateAtMidnight(employer.StartedAt),
		EndedAt:   dateAtMidnight(employer.EndedAt),
		IsCurrent: employer.IsCurrent(),
	}
}

type EducationData struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	City              *string `json:"city"`
	State             *string `json:"state"`
	MajorDegree       *string `json:"major_degree"`
	EarnedMajorDegree bool    `json:"earned_major_degree"`
	MinorDegree       *string `json:"minor_degree"`
	EarnedMinorDegree bool    `json:"earned_minor_degree"`
	StartedAt         *string `json:"started_at"`
	EndedAt           *string `json:"ended_at"`
	IsCurrent         bool    `json:"is_current"`
}

func EducationDataFrom(education *models.Education) EducationData {
	return EducationData{
		ID:                education.ID.String(),
		Name:              education.Name,
		City:              education.City,
		State:             education.State,
		MajorDegree:       education.MajorDegree,
		EarnedMajorDegree: education.EarnedMajor(),
		MinorDegree:       education.MinorDegree,
		EarnedMinorDegree: education.EarnedMinor(),
		StartedAt:         dateAtMidnight(education.StartedAt),
		EndedAt:           dateAtMidnight(education.EndedAt),
		IsCurrent:         education.IsCurrent(),
	}
}
