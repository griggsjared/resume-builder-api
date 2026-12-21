package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"uuid"
)

type ApiToken struct {
	ID            uuid.UUID  `json:"id"`
	TokenableType string     `json:"tokenable_type"`
	TokenableID   uuid.UUID  `json:"tokenable_id"`
	Name          string     `json:"name"`
	Token         string     `json:"token"`
	Abilities     *string    `json:"abilities"`
	LastUsedAt    *time.Time `json:"last_used_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (ApiToken) TableName() string {
	return "personal_access_tokens"
}

func (t ApiToken) ExpiresIn(ctx context.Context) int64 {
	if t.ExpiresAt == nil {
		return 0
	}

	return int64(t.ExpiresAt.Sub(date.Now(ctx)).Seconds())
}

func (t ApiToken) IsExpired(ctx context.Context) bool {
	return t.ExpiresAt != nil && !t.ExpiresAt.After(date.Now(ctx))
}
