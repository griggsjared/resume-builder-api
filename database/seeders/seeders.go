package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/hash"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
	"app/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	email := "test@example.com"
	password := "P@ssw0rd"

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Email = email
		user.Role = models.RoleAdmin
		user.Password = hashed
	})
	if err != nil {
		return err
	}

	_, plainTextToken, err := services.From(ctx).AccessTokens.Generate(ctx, &user, "test-token", nil)
	if err != nil {
		return err
	}

	fmt.Println("Test user created:")
	fmt.Println("Email: " + email)
	fmt.Println("Password: " + password)
	fmt.Println("Access Token: " + plainTextToken)
	fmt.Println("Warning: this seeded token never expires. Development only — never seed this in production.")

	subject := factories.Subject.
		Has(2, factories.SubjectHighlight, "highlights").
		Has(3, factories.Skill, "skills").
		Has(3, factories.Employer.Has(2, factories.EmployerHighlight, "highlights"), "employers").
		Has(3, factories.Education.Has(2, factories.EducationHighlight, "highlights"), "education")

	_, err = factories.User.State(factories.Basic).Has(2, subject, "subjects").CreateMany(ctx, 10)

	return err
}
