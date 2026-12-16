package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

type principal struct {
	UserID string
}

type principalKey struct{}

func hashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", errors.New("password must contain between 12 and 1024 bytes")
	}
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	// Argon2id parameters: 64 MiB, 3 iterations, 2 lanes, 32-byte key.
	key := argon2.IDKey([]byte(password), salt[:], 3, 64*1024, 2, 32)
	return "argon2id$v=19$m=65536,t=3,p=2$" +
		base64.RawStdEncoding.EncodeToString(salt[:]) + "$" +
		base64.RawStdEncoding.EncodeToString(key), nil
}

func HashPasswordForBootstrap(password string) (string, error) { return hashPassword(password) }

func verifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "argon2id" || parts[1] != "v=19" || parts[2] != "m=65536,t=3,p=2" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(salt) != 16 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return subtleCompare(actual, expected)
}

func subtleCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

func newOpaqueToken() (raw string, digest []byte, err error) {
	var token [32]byte
	if _, err = rand.Read(token[:]); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(token[:])
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func tokenDigest(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func authMiddleware(pool *pgxpool.Pool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeAPIError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", false)
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if len(raw) < 40 || len(raw) > 128 {
			writeAPIError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Invalid credentials", false)
			return
		}
		var userID string
		err := pool.QueryRow(r.Context(), `
			SELECT user_id::text
			FROM auth_sessions
			WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
		`, tokenDigest(raw)).Scan(&userID)
		if err != nil {
			writeAPIError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Invalid or expired credentials", false)
			return
		}
		next.ServeHTTP(w, r.WithContext(contextWithPrincipal(r, userID)))
	})
}

func contextWithPrincipal(r *http.Request, userID string) context.Context {
	return context.WithValue(r.Context(), principalKey{}, principal{UserID: userID})
}

func bearerExpiry() time.Time { return time.Now().UTC().Add(12 * time.Hour) }

func tokenFingerprint(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}
