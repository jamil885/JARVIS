package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type integrationIdentity struct {
	userID    string
	sessionID string
	token     string
}

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("JARVIS_HTTP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("JARVIS_HTTP_TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect PostgreSQL: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func createIntegrationIdentity(t *testing.T, pool *pgxpool.Pool) integrationIdentity {
	t.Helper()
	ctx := context.Background()
	userID, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	sessionID, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	raw, digest, err := newOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	username := "integration-" + userID
	if _, err := pool.Exec(ctx, `INSERT INTO users(id, username, password_hash) VALUES($1,$2,'integration-test-hash')`, userID, username); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth_sessions(id,user_id,token_hash,expires_at) VALUES($1,$2,$3,now()+interval '1 hour')`, mustID(), userID, digest); err != nil {
		t.Fatalf("insert auth session: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sessions(id,user_id,title) VALUES($1,$2,'integration')`, sessionID, userID); err != nil {
		t.Fatalf("insert chat session: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM api_rate_limits WHERE bucket_key=$1`, "user:"+userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	return integrationIdentity{userID: userID, sessionID: sessionID, token: raw}
}

func integrationRequest(handler http.Handler, method, path, token string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestPostgresSessionOwnershipAndMessageCursor(t *testing.T) {
	pool := integrationPool(t)
	owner := createIntegrationIdentity(t, pool)
	other := createIntegrationIdentity(t, pool)
	handler := NewCoreHandler(pool, MockProvider{})

	response := integrationRequest(handler, http.MethodGet, "/api/v1/sessions/"+owner.sessionID, other.token, nil)
	if response.Code != http.StatusNotFound {
		t.Fatalf("cross-user session lookup status = %d, want 404", response.Code)
	}

	for i := 1; i <= 4; i++ {
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}
		_, err = pool.Exec(context.Background(), `INSERT INTO messages(id,session_id,user_id,sequence_no,role,content) VALUES($1,$2,$3,$4,'user',$5)`, id, owner.sessionID, owner.userID, i, string(rune('a'+i-1)))
		if err != nil {
			t.Fatalf("insert message %d: %v", i, err)
		}
	}
	first := integrationRequest(handler, http.MethodGet, "/api/v1/sessions/"+owner.sessionID+"/messages?limit=2", owner.token, nil)
	if first.Code != http.StatusOK {
		t.Fatalf("first page status = %d: %s", first.Code, first.Body.String())
	}
	var page struct {
		Items []struct {
			Sequence int64 `json:"sequence"`
		} `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Items[0].Sequence != 3 || page.Items[1].Sequence != 4 || page.NextCursor == nil {
		t.Fatalf("unexpected first page: %+v", page)
	}
	second := integrationRequest(handler, http.MethodGet, "/api/v1/sessions/"+owner.sessionID+"/messages?limit=2&cursor="+*page.NextCursor, owner.token, nil)
	if second.Code != http.StatusOK {
		t.Fatalf("second page status = %d: %s", second.Code, second.Body.String())
	}
	var next struct {
		Items []struct {
			Sequence int64 `json:"sequence"`
		} `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &next); err != nil {
		t.Fatal(err)
	}
	if len(next.Items) != 2 || next.Items[0].Sequence != 1 || next.Items[1].Sequence != 2 || next.NextCursor != nil {
		t.Fatalf("unexpected second page: %+v", next)
	}
}

func TestPostgresMessageAuditFailureRollsBackExchange(t *testing.T) {
	pool := integrationPool(t)
	identity := createIntegrationIdentity(t, pool)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		CREATE OR REPLACE FUNCTION jarvis_test_reject_message_audit() RETURNS trigger AS $$
		BEGIN
			IF NEW.event_type = 'message.exchange' THEN
				RAISE EXCEPTION 'forced audit failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`)
	if err != nil {
		t.Fatalf("create audit failure function: %v", err)
	}
	_, err = pool.Exec(ctx, `
		CREATE TRIGGER jarvis_test_reject_message_audit
		BEFORE INSERT ON audit_events FOR EACH ROW
		EXECUTE FUNCTION jarvis_test_reject_message_audit()
	`)
	if err != nil {
		t.Fatalf("install audit failure trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS jarvis_test_reject_message_audit ON audit_events`)
		_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS jarvis_test_reject_message_audit()`)
	})

	handler := NewCoreHandler(pool, MockProvider{})
	body := []byte(`{"content":"transaction rollback check"}`)
	response := integrationRequest(handler, http.MethodPost, "/api/v1/sessions/"+identity.sessionID+"/messages", identity.token, body)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("message exchange status = %d, want 503: %s", response.Code, response.Body.String())
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE session_id=$1`, identity.sessionID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("message rows after failed audit = %d, want 0", count)
	}
}

func TestPostgresLoginRateLimitIsAtomicUnderConcurrency(t *testing.T) {
	pool := integrationPool(t)
	const testIP = "198.51.100.44"
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DELETE FROM api_rate_limits WHERE bucket_key=$1`, "login:"+testIP); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM api_rate_limits WHERE bucket_key=$1`, "login:"+testIP)
	})

	handler := NewCoreHandler(pool, MockProvider{})
	const attempts = 20
	type loginResult struct {
		status     int
		retryAfter string
	}
	results := make(chan loginResult, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"missing-user","password":"incorrect-password"}`))
			req.RemoteAddr = testIP + ":4567"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			results <- loginResult{status: rec.Code, retryAfter: rec.Header().Get("Retry-After")}
		}()
	}
	wg.Wait()
	close(results)

	var unauthorized, limited int
	for result := range results {
		switch result.status {
		case http.StatusUnauthorized:
			unauthorized++
		case http.StatusTooManyRequests:
			limited++
		default:
			t.Fatalf("unexpected login status: %d", result.status)
		}
		if result.status == http.StatusTooManyRequests {
			if result.retryAfter == "" {
				t.Fatal("429 response omitted Retry-After")
			}
			seconds, err := strconv.Atoi(result.retryAfter)
			if err != nil {
				t.Fatalf("Retry-After %q is not an integer number of seconds", result.retryAfter)
			}
			if seconds < 1 || seconds > 60 {
				t.Fatalf("Retry-After = %d seconds, want a value in [1, 60]", seconds)
			}
		}
	}

	var count int
	if err := pool.QueryRow(ctx, `SELECT request_count FROM api_rate_limits WHERE bucket_key=$1`, "login:"+testIP).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != attempts {
		t.Fatalf("persisted request_count = %d, want %d", count, attempts)
	}
}

func installAuditFailureTrigger(t *testing.T, pool *pgxpool.Pool, eventType string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), fmt.Sprintf(`
		CREATE OR REPLACE FUNCTION jarvis_test_reject_selected_audit() RETURNS trigger AS $$
		BEGIN
			IF NEW.event_type = '%s' THEN
				RAISE EXCEPTION 'forced audit failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`, eventType)); err != nil {
		t.Fatalf("create audit failure function for %s: %v", eventType, err)
	}
	if _, err := pool.Exec(context.Background(), `
		CREATE TRIGGER jarvis_test_reject_selected_audit
		BEFORE INSERT ON audit_events FOR EACH ROW
		EXECUTE FUNCTION jarvis_test_reject_selected_audit()
	`); err != nil {
		t.Fatalf("install audit failure trigger for %s: %v", eventType, err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS jarvis_test_reject_selected_audit ON audit_events`)
		_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS jarvis_test_reject_selected_audit()`)
	})
}

func TestPostgresLoginAuditFailureIsFailClosed(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	userID, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	passwordHash, err := hashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users(id, username, password_hash) VALUES($1,$2,$3)`, userID, "audit-login-"+userID, passwordHash); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM auth_sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	installAuditFailureTrigger(t, pool, "auth.login")
	handler := NewCoreHandler(pool, MockProvider{})
	body := []byte(fmt.Sprintf(`{"username":"%s","password":"correct-horse-battery-staple"}`, "audit-login-"+userID))
	response := integrationRequest(handler, http.MethodPost, "/api/v1/auth/login", "", body)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("login status = %d, want 503: %s", response.Code, response.Body.String())
	}
	var sessions int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auth_sessions WHERE user_id=$1`, userID).Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 0 {
		t.Fatalf("auth sessions after failed audit = %d, want 0", sessions)
	}
}

func TestPostgresLogoutAuditFailureDoesNotRevokeToken(t *testing.T) {
	pool := integrationPool(t)
	identity := createIntegrationIdentity(t, pool)
	installAuditFailureTrigger(t, pool, "auth.logout")
	handler := NewCoreHandler(pool, MockProvider{})
	response := integrationRequest(handler, http.MethodPost, "/api/v1/auth/logout", identity.token, nil)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("logout status = %d, want 503: %s", response.Code, response.Body.String())
	}
	var active bool
	if err := pool.QueryRow(context.Background(), `
		SELECT revoked_at IS NULL FROM auth_sessions WHERE token_hash=$1
	`, tokenDigest(identity.token)).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("token was revoked despite audit failure")
	}
}

func TestPostgresCreateSessionAuditFailureRollsBackSession(t *testing.T) {
	pool := integrationPool(t)
	identity := createIntegrationIdentity(t, pool)
	installAuditFailureTrigger(t, pool, "session.create")
	handler := NewCoreHandler(pool, MockProvider{})
	response := integrationRequest(handler, http.MethodPost, "/api/v1/sessions", identity.token, []byte(`{"title":"must rollback"}`))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("create session status = %d, want 503: %s", response.Code, response.Body.String())
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM sessions WHERE user_id=$1 AND title='must rollback'`, identity.userID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("sessions after failed audit = %d, want 0", count)
	}
}

func TestPostgresRateLimitSurvivesHandlerRestart(t *testing.T) {
	pool := integrationPool(t)
	const testIP = "198.51.100.45"
	ctx := context.Background()
	key := "login:" + testIP
	if _, err := pool.Exec(ctx, `DELETE FROM api_rate_limits WHERE bucket_key=$1`, key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM api_rate_limits WHERE bucket_key=$1`, key)
	})
	firstHandler := NewCoreHandler(pool, MockProvider{})
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"missing","password":"incorrect"}`))
		req.RemoteAddr = testIP + ":4567"
		rec := httptest.NewRecorder()
		firstHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d, want 401", i+1, rec.Code)
		}
	}
	// A fresh handler models a process restart; the counter must remain in PostgreSQL.
	restartedHandler := NewCoreHandler(pool, MockProvider{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"missing","password":"incorrect"}`))
	req.RemoteAddr = testIP + ":4567"
	rec := httptest.NewRecorder()
	restartedHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("first request after handler restart status = %d, want 429", rec.Code)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT request_count FROM api_rate_limits WHERE bucket_key=$1`, key).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 6 {
		t.Fatalf("persisted request_count = %d, want 6", count)
	}
}

func TestPostgresAuthenticatedUserRateLimit(t *testing.T) {
	pool := integrationPool(t)
	identity := createIntegrationIdentity(t, pool)
	key := "user:" + identity.userID
	if _, err := pool.Exec(context.Background(), `DELETE FROM api_rate_limits WHERE bucket_key=$1`, key); err != nil {
		t.Fatal(err)
	}
	handler := NewCoreHandler(pool, MockProvider{})
	for i := 1; i <= 121; i++ {
		response := integrationRequest(handler, http.MethodGet, "/api/v1/sessions/"+identity.sessionID, identity.token, nil)
		want := http.StatusOK
		if i == 121 {
			want = http.StatusTooManyRequests
			if response.Header().Get("Retry-After") == "" {
				t.Fatal("429 response omitted Retry-After")
			}
		}
		if response.Code != want {
			t.Fatalf("request %d status = %d, want %d: %s", i, response.Code, want, response.Body.String())
		}
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT request_count FROM api_rate_limits WHERE bucket_key=$1`, key).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 121 {
		t.Fatalf("persisted user request_count = %d, want 121", count)
	}
}

func TestPostgresRateLimitBucketCleanup(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	const staleKey = "test:stale-rate-limit-bucket"
	const maintenanceKey = "maintenance:rate-limit-cleanup"
	if _, err := pool.Exec(ctx, `DELETE FROM api_rate_limits WHERE bucket_key IN ($1,$2)`, staleKey, maintenanceKey); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO api_rate_limits(bucket_key,window_started_at,request_count,updated_at)
		VALUES($1,now()-interval '25 hours',1,now()-interval '25 hours')
	`, staleKey); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM api_rate_limits WHERE bucket_key IN ($1,$2)`, staleKey, maintenanceKey)
	})
	handler := &coreHandler{pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for i := 0; i < 100; i++ {
		if err := handler.cleanupRateLimitBuckets(req); err != nil {
			t.Fatalf("cleanup tick %d: %v", i+1, err)
		}
	}
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM api_rate_limits WHERE bucket_key=$1)`, staleKey).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("stale rate-limit bucket was not deleted after cleanup threshold")
	}
}


func TestPostgresDeniedLoginAuditFailureIsFailClosed(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	userID, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	passwordHash, err := hashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	username := "audit-denied-" + userID
	if _, err := pool.Exec(ctx, `INSERT INTO users(id, username, password_hash) VALUES($1,$2,$3)`, userID, username, passwordHash); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM auth_sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	installAuditFailureTrigger(t, pool, "auth.login")
	handler := NewCoreHandler(pool, MockProvider{})
	body := []byte(fmt.Sprintf(`{"username":%q,"password":"incorrect-password"}`, username))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.RemoteAddr = "198.51.100.46:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("denied login status = %d, want 503: %s", rec.Code, rec.Body.String())
	}
	var sessions int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auth_sessions WHERE user_id=$1`, userID).Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 0 {
		t.Fatalf("auth sessions after denied login audit failure = %d, want 0", sessions)
	}
}
