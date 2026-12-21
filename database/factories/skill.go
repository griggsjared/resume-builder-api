package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Skill = factory.New(func(fake *factory.Faker) models.Skill {
	return models.Skill{
		Name:     fake.Word(),
		Category: new(fake.Pick("Cumque", "Occaecati", "Minus")),
		Sort:     int64(fake.Number(1, 9999)),
	}
})

func Uncategorized(_ *factory.Faker, skill *models.Skill) {
	skill.Category = nil
}
