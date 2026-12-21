package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Email:    fake.Unique().Email(),
		Role:     models.RoleBasic,
		Password: fake.Password(),
	}
})

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}

func Basic(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleBasic
}
