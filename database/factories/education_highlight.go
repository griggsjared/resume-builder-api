package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var EducationHighlight = factory.New(func(fake *factory.Faker) models.EducationHighlight {
	return models.EducationHighlight{
		Content: fake.Paragraph(),
		Sort:    int64(fake.Number(1, 9999)),
	}
})
