package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Subject = factory.New(func(fake *factory.Faker) models.Subject {
	return models.Subject{
		FirstName:   fake.FirstName(),
		LastName:    new(fake.LastName()),
		Title:       new(fake.Word()),
		Email:       new(fake.Unique().Email()),
		PhoneNumber: new(fake.PhoneNumber()),
		City:        new(fake.City()),
		State:       new(fake.State()),
		Overview:    new(fake.Paragraph()),
	}
})
