package repository

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

const revokedKeyPrefix = "auth:revoked:"

type tokenDenylistRepository struct {
	client *goredis.Client
}

// NewTokenDenylistRepository returns the domain.TokenDenylist backed by Redis. Each entry has
// a TTL, so Redis deletes it by itself once the token would have expired anyway.
func NewTokenDenylistRepository(client *goredis.Client) domain.TokenDenylist {
	return &tokenDenylistRepository{client: client}
}

// Revoke marks the token ID as revoked for ttl.
func (tr *tokenDenylistRepository) Revoke(ctx context.Context, tokenID string, ttl time.Duration) error {
	if err := tr.client.Set(ctx, revokedKeyPrefix+tokenID, 1, ttl).Err(); err != nil {
		return fmt.Errorf("redis set: %w", err)
	}
	return nil
}

// IsRevoked reports whether the token ID is on the denylist.
func (tr *tokenDenylistRepository) IsRevoked(ctx context.Context, tokenID string) (bool, error) {
	count, err := tr.client.Exists(ctx, revokedKeyPrefix+tokenID).Result()
	if err != nil {
		return false, fmt.Errorf("redis exists: %w", err)
	}
	return count > 0, nil
}
