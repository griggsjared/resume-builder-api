package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var EmployerHighlight = factory.New(func(fake *factory.Faker) models.EmployerHighlight {
	return models.EmployerHighlight{
		Content: fake.Paragraph(),
		Sort:    int64(fake.Number(1, 9999)),
	}
})
