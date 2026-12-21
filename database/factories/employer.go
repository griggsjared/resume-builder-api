package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Employer = factory.New(func(fake *factory.Faker) models.Employer {
	startedAt := fake.PastDate(1825 * 24 * time.Hour)
	endedAt := fake.DateBetween(startedAt, date.Of(fake.Now()))

	return models.Employer{
		Name:      fake.Company(),
		City:      new(fake.City()),
		State:     new(fake.State()),
		StartedAt: &startedAt,
		EndedAt:   &endedAt,
	}
})

func CurrentEmployer(_ *factory.Faker, employer *models.Employer) {
	employer.EndedAt = nil
}
