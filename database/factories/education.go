package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Education = factory.New(func(fake *factory.Faker) models.Education {
	startedAt := fake.PastDate(1825 * 24 * time.Hour)
	endedAt := fake.DateBetween(startedAt, date.Of(fake.Now()))

	return models.Education{
		Name:        fake.Company(),
		City:        new(fake.City()),
		State:       new(fake.State()),
		MajorDegree: new(fake.Word()),
		MinorDegree: new(fake.Word()),
		StartedAt:   &startedAt,
		EndedAt:     &endedAt,
	}
})

func CurrentEducation(_ *factory.Faker, education *models.Education) {
	education.EndedAt = nil
}
