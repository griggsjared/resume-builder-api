package services

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type UserInput struct {
	ID       *uuid.UUID
	Email    string
	Role     models.UserRole
	Password *string
}

type UsersService struct{}

func (UsersService) Upsert(ctx context.Context, input UserInput) (models.User, error) {
	if input.ID != nil {
		user, err := model.Find[models.User](ctx, *input.ID)
		if err == nil {
			values := db.Values{"email": input.Email, "role": input.Role}

			if input.Password != nil {
				hashed, err := hash.Make(ctx, *input.Password)
				if err != nil {
					return models.User{}, err
				}

				values["password"] = hashed
			}

			if err := model.Update(ctx, &user, values); err != nil {
				return models.User{}, err
			}

			return user, nil
		}

		if !db.IsNotFound(err) {
			return models.User{}, err
		}
	}

	if input.Password == nil {
		return models.User{}, fmt.Errorf("creating a user requires a password")
	}

	hashed, err := hash.Make(ctx, *input.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Email: input.Email, Role: input.Role, Password: hashed}

	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (UsersService) Delete(ctx context.Context, user *models.User) error {
	if _, err := model.Query[models.ApiToken]().WhereEq("tokenable_id", user.ID).Delete(ctx); err != nil {
		return err
	}

	return model.Delete(ctx, user)
}
