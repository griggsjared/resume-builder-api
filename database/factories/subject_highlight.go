package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var SubjectHighlight = factory.New(func(fake *factory.Faker) models.SubjectHighlight {
	return models.SubjectHighlight{
		Content: fake.Paragraph(),
		Sort:    int64(fake.Number(1, 9999)),
	}
})
