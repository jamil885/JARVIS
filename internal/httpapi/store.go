package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type coreStore struct{ pool *pgxpool.Pool }

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func (s *coreStore) audit(ctx context.Context, actor, event, resource string, resourceID *string, outcome, requestID string) {
	id, err := newID()
	if err != nil {
		return
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO audit_events (id, actor_user_id, event_type, resource_type, resource_id, outcome, request_id)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, NULLIF($5, '')::uuid, $6, $7)
	`, id, actor, event, resource, valueOrEmpty(resourceID), outcome, requestID)
}

func valueOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
