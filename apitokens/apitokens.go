package apitokens

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const TokenExpirationSeconds = 3600

const lastUsedRefreshAfter = 60 * time.Second

func HashToken(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}

func SecretFrom(plainText string) string {
	if idx := strings.LastIndex(plainText, "|"); idx >= 0 {
		return plainText[idx+1:]
	}

	return plainText
}

func TokenExpiry(ctx context.Context) time.Time {
	return date.Now(ctx).Add(TokenExpirationSeconds * time.Second)
}

func CurrentToken(ctx context.Context, bearer string) (*models.ApiToken, error) {
	if bearer == "" {
		return nil, nil
	}

	token, err := model.Query[models.ApiToken]().
		WhereEq("token", HashToken(SecretFrom(bearer))).
		First(ctx)

	return auth.Found(&token, err)
}

func User(r *web.Request) (*models.User, error) {
	token, err := CurrentToken(r, r.BearerToken())
	if err != nil || token == nil {
		return nil, err
	}

	if token.IsExpired(r) {
		return nil, nil
	}

	now := date.Now(r)
	if token.LastUsedAt == nil || !token.LastUsedAt.Add(lastUsedRefreshAfter).After(now) {
		if err := model.Update(r, token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	user, err := model.Query[models.User]().WhereEq("id", token.TokenableID).First(r)

	return auth.Found(&user, err)
}
