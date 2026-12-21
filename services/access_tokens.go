package services

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/apitokens"
	"app/models"
)

type AccessTokensService struct{}

func (AccessTokensService) Generate(ctx context.Context, user *models.User, name string, expiresAt *time.Time) (models.ApiToken, string, error) {
	secret := randomSecret(40)

	token := models.ApiToken{
		TokenableType: "User",
		TokenableID:   user.ID,
		Name:          name,
		Token:         apitokens.HashToken(secret),
		ExpiresAt:     expiresAt,
	}

	if err := model.Create(ctx, &token); err != nil {
		return models.ApiToken{}, "", err
	}

	return token, token.ID.String() + "|" + secret, nil
}

func (AccessTokensService) Refresh(ctx context.Context, token *models.ApiToken) (*models.ApiToken, string, error) {
	if token.ExpiresAt == nil || token.IsExpired(ctx) {
		return nil, "", nil
	}

	name := token.Name

	owner, err := model.Find[models.User](ctx, token.TokenableID)
	if err != nil {
		return nil, "", err
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, token, db.Values{"expires_at": now}); err != nil {
		return nil, "", err
	}

	newToken, plainText, err := (AccessTokensService{}).Generate(ctx, &owner, name, ptr(apitokens.TokenExpiry(ctx)))
	if err != nil {
		return nil, "", err
	}

	return &newToken, plainText, nil
}

func (AccessTokensService) Delete(ctx context.Context, token *models.ApiToken) error {
	return model.Delete(ctx, token)
}

func (AccessTokensService) RevokeAllForUser(ctx context.Context, userID uuid.UUID, except *uuid.UUID) error {
	query := model.Query[models.ApiToken]().WhereEq("tokenable_id", userID)
	if except != nil {
		query = query.WhereNe("id", *except)
	}

	_, err := query.Delete(ctx)

	return err
}

func (AccessTokensService) PruneExpired(ctx context.Context) (int64, error) {
	return model.Query[models.ApiToken]().
		WhereLe("expires_at", date.Now(ctx)).
		Delete(ctx)
}

func randomSecret(length int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}

	var builder strings.Builder
	for _, b := range bytes {
		builder.WriteByte(letters[int(b)%len(letters)])
	}

	return builder.String()
}

func ptr[T any](value T) *T {
	return &value
}
