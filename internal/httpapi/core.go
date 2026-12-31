package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type apiError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
	Retryable bool   `json:"retryable"`
}

type coreHandler struct {
	pool     *pgxpool.Pool
	provider ModelProvider
}

func NewCoreHandler(pool *pgxpool.Pool, provider ModelProvider) http.Handler {
	if provider == nil {
		provider = MockProvider{}
	}
	h := &coreHandler{pool: pool, provider: provider}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "alive", "service": "jarvis-core"})
	})
	mux.HandleFunc("GET /api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		if pool == nil || pool.Ping(r.Context()) != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "DEPENDENCY_NOT_READY", "Core dependencies are not ready", true)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "service": "jarvis-core"})
	})
	mux.Handle("POST /api/v1/auth/login", h.loginRateLimit(http.HandlerFunc(h.login)))
	protected := http.NewServeMux()
	protected.HandleFunc("POST /api/v1/auth/logout", h.logout)
	protected.HandleFunc("POST /api/v1/sessions", h.createSession)
	protected.HandleFunc("GET /api/v1/sessions/{sessionID}", h.getSession)
	protected.HandleFunc("GET /api/v1/sessions/{sessionID}/messages", h.listMessages)
	protected.HandleFunc("POST /api/v1/sessions/{sessionID}/messages", h.createMessage)
	mux.Handle("/", authMiddleware(pool, h.userRateLimit(protected)))
	return requestIDMiddleware(mux)
}

func (h *coreHandler) loginRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h.cleanupRateLimitBuckets(r); err != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "RATE_LIMIT_UNAVAILABLE", "Could not maintain request limits", true)
			return
		}
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if ip == "" {
			ip = "unknown"
		}
		key := "login:" + ip
		var allowed bool
		var retryAfter int
		err = h.pool.QueryRow(r.Context(), `
			INSERT INTO api_rate_limits(bucket_key, window_started_at, request_count)
			VALUES ($1, now(), 1)
			ON CONFLICT (bucket_key) DO UPDATE SET
				window_started_at = CASE WHEN api_rate_limits.window_started_at <= now() - interval '1 minute' THEN now() ELSE api_rate_limits.window_started_at END,
				request_count = CASE WHEN api_rate_limits.window_started_at <= now() - interval '1 minute' THEN 1 ELSE api_rate_limits.request_count + 1 END,
				updated_at = now()
			RETURNING request_count <= 5,
				GREATEST(1, CEIL(EXTRACT(EPOCH FROM (window_started_at + interval '1 minute' - now()))))::int
		`, key).Scan(&allowed, &retryAfter)
		if err != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "RATE_LIMIT_UNAVAILABLE", "Could not verify request limit", true)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeAPIError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many login attempts", true)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *coreHandler) userRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h.cleanupRateLimitBuckets(r); err != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "RATE_LIMIT_UNAVAILABLE", "Could not maintain request limits", true)
			return
		}
		userID, ok := currentPrincipal(r)
		if !ok {
			writeAPIError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", false)
			return
		}
		key := "user:" + userID
		var allowed bool
		var retryAfter int
		err := h.pool.QueryRow(r.Context(), `
			INSERT INTO api_rate_limits(bucket_key, window_started_at, request_count)
			VALUES ($1, now(), 1)
			ON CONFLICT (bucket_key) DO UPDATE SET
				window_started_at = CASE WHEN api_rate_limits.window_started_at <= now() - interval '1 minute' THEN now() ELSE api_rate_limits.window_started_at END,
				request_count = CASE WHEN api_rate_limits.window_started_at <= now() - interval '1 minute' THEN 1 ELSE api_rate_limits.request_count + 1 END,
				updated_at = now()
			RETURNING request_count <= 120,
				GREATEST(1, CEIL(EXTRACT(EPOCH FROM (window_started_at + interval '1 minute' - now()))))::int
		`, key).Scan(&allowed, &retryAfter)
		if err != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "RATE_LIMIT_UNAVAILABLE", "Could not verify request limit", true)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeAPIError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests", true)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *coreHandler) cleanupRateLimitBuckets(r *http.Request) error {
	var cleanupDue bool
	err := h.pool.QueryRow(r.Context(), `
		WITH tick AS (
			INSERT INTO api_rate_limits(bucket_key, window_started_at, request_count)
			VALUES ('maintenance:rate-limit-cleanup', now(), 1)
			ON CONFLICT (bucket_key) DO UPDATE SET
				window_started_at = CASE
					WHEN api_rate_limits.window_started_at <= now() - interval '24 hours' THEN now()
					ELSE api_rate_limits.window_started_at
				END,
				request_count = CASE
					WHEN api_rate_limits.window_started_at <= now() - interval '24 hours' THEN 1
					ELSE api_rate_limits.request_count + 1
				END,
				updated_at = now()
			RETURNING request_count
		),
		cleanup AS (
			DELETE FROM api_rate_limits
			WHERE bucket_key <> 'maintenance:rate-limit-cleanup'
			  AND updated_at < now() - interval '24 hours'
			  AND (SELECT request_count FROM tick) % 100 = 0
			RETURNING 1
		)
		SELECT request_count % 100 = 0 FROM tick
	`).Scan(&cleanupDue)
	_ = cleanupDue // The data-modifying CTE performs cleanup when the 100-request threshold is reached.
	return err
}

func writeAPIError(w http.ResponseWriter, r *http.Request, status int, code, message string, retryable bool) {
	id, _ := r.Context().Value(requestIDKey{}).(string)
	writeJSON(w, status, map[string]apiError{"error": {Code: code, Message: message, RequestID: id, Retryable: retryable}})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request must contain one JSON value")
	}
	return nil
}

func currentPrincipal(r *http.Request) (string, bool) {
	p, ok := r.Context().Value(principalKey{}).(principal)
	return p.UserID, ok && p.UserID != ""
}

func (h *coreHandler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &in); err != nil || strings.TrimSpace(in.Username) == "" || in.Password == "" {
		writeAPIError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Username and password are required", false)
		return
	}
	var userID, passwordHash string
	err := h.pool.QueryRow(r.Context(), `SELECT id::text,password_hash FROM users WHERE lower(username)=lower($1) AND status='active'`, strings.TrimSpace(in.Username)).Scan(&userID, &passwordHash)
	if err != nil || !verifyPassword(passwordHash, in.Password) {
		if auditErr := h.writeAudit(r, nil, "", "auth.login", "", nil, "denied"); auditErr != nil {
			writeAPIError(w, r, http.StatusServiceUnavailable, "AUDIT_UNAVAILABLE", "Could not record authentication attempt", true)
			return
		}
		writeAPIError(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username or password", false)
		return
	}
	raw, digest, err := newOpaqueToken()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create session", false)
		return
	}
	sessionID, err := newID()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create session", false)
		return
	}
	expires := time.Now().UTC().Add(12 * time.Hour)
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Could not begin login transaction", true)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at) VALUES ($1,$2,$3,$4)`, sessionID, userID, digest, expires); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create session", true)
		return
	}
	if err = h.writeAuditTx(r, tx, userID, "auth.login", "", nil, "success"); err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "AUDIT_UNAVAILABLE", "Could not record login", true)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not commit login", true)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": raw, "token_type": "Bearer", "expires_at": expires})
}

func (h *coreHandler) logout(w http.ResponseWriter, r *http.Request) {
	userID, _ := currentPrincipal(r)
	raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Could not begin logout transaction", true)
		return
	}
	defer tx.Rollback(r.Context())
	_, err = tx.Exec(r.Context(), `UPDATE auth_sessions SET revoked_at=now() WHERE token_hash=$1 AND user_id=$2 AND revoked_at IS NULL`, tokenDigest(raw), userID)
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not revoke session", true)
		return
	}
	if err = h.writeAuditTx(r, tx, userID, "auth.logout", "", nil, "success"); err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "AUDIT_UNAVAILABLE", "Could not record logout", true)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not commit logout", true)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *coreHandler) createSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := currentPrincipal(r)
	var in struct {
		Title string `json:"title"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &in); err != nil {
			writeAPIError(w, r, 400, "INVALID_REQUEST", "Invalid JSON body", false)
			return
		}
	}
	if len(in.Title) > 200 {
		writeAPIError(w, r, 400, "INVALID_REQUEST", "Title is too long", false)
		return
	}
	id, err := newID()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create session", false)
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Could not begin session transaction", true)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `INSERT INTO sessions(id,user_id,title) VALUES($1,$2,$3)`, id, userID, in.Title); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create session", true)
		return
	}
	if err = h.writeAuditTx(r, tx, userID, "session.create", "session", &id, "success"); err != nil {
		writeAPIError(w, r, http.StatusServiceUnavailable, "AUDIT_UNAVAILABLE", "Could not record session creation", true)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not commit session", true)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "title": in.Title, "status": "active", "created_at": time.Now().UTC()})
}

func (h *coreHandler) getSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := currentPrincipal(r)
	id := r.PathValue("sessionID")
	var title, status string
	var created, updated time.Time
	err := h.pool.QueryRow(r.Context(), `SELECT title,status,created_at,updated_at FROM sessions WHERE id=$1 AND user_id=$2`, id, userID).Scan(&title, &status, &created, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAPIError(w, r, 404, "NOT_FOUND", "Session not found", false)
		return
	}
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not retrieve session", true)
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "title": title, "status": status, "created_at": created, "updated_at": updated})
}

func (h *coreHandler) listMessages(w http.ResponseWriter, r *http.Request) {
	userID, _ := currentPrincipal(r)
	id := r.PathValue("sessionID")
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			writeAPIError(w, r, 400, "INVALID_LIMIT", "limit must be between 1 and 100", false)
			return
		}
		limit = n
	}
	var before int64
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil || len(decoded) == 0 || len(decoded) > 19 {
			writeAPIError(w, r, 400, "INVALID_CURSOR", "cursor is invalid", false)
			return
		}
		before, err = strconv.ParseInt(string(decoded), 10, 64)
		if err != nil || before < 1 {
			writeAPIError(w, r, 400, "INVALID_CURSOR", "cursor is invalid", false)
			return
		}
	}
	var rows pgx.Rows
	var err error
	if before > 0 {
		rows, err = h.pool.Query(r.Context(), `SELECT id::text,sequence_no,role,content,status,created_at FROM messages WHERE session_id=$1 AND user_id=$2 AND sequence_no<$3 ORDER BY sequence_no DESC LIMIT $4`, id, userID, before, limit+1)
	} else {
		rows, err = h.pool.Query(r.Context(), `SELECT id::text,sequence_no,role,content,status,created_at FROM messages WHERE session_id=$1 AND user_id=$2 ORDER BY sequence_no DESC LIMIT $3`, id, userID, limit+1)
	}
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not retrieve messages", true)
		return
	}
	defer rows.Close()
	type messageItem struct {
		ID        string    `json:"id"`
		Sequence  int64     `json:"sequence"`
		Role      string    `json:"role"`
		Content   string    `json:"content"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
	}
	items := make([]messageItem, 0, limit+1)
	for rows.Next() {
		var item messageItem
		if err := rows.Scan(&item.ID, &item.Sequence, &item.Role, &item.Content, &item.Status, &item.CreatedAt); err != nil {
			writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not read messages", true)
			return
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not read messages", true)
		return
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var nextCursor any
	if hasMore && len(items) > 0 {
		nextCursor = base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(items[len(items)-1].Sequence, 10)))
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	writeJSON(w, 200, map[string]any{"items": items, "next_cursor": nextCursor})
}

func (h *coreHandler) createMessage(w http.ResponseWriter, r *http.Request) {
	userID, _ := currentPrincipal(r)
	sessionID := r.PathValue("sessionID")
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &in); err != nil || strings.TrimSpace(in.Content) == "" || len(in.Content) > 32000 {
		writeAPIError(w, r, 400, "INVALID_MESSAGE", "content must contain 1 to 32000 bytes", false)
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeAPIError(w, r, 503, "DATABASE_UNAVAILABLE", "Could not begin transaction", true)
		return
	}
	defer tx.Rollback(r.Context())
	var owner string
	err = tx.QueryRow(r.Context(), `SELECT user_id::text FROM sessions WHERE id=$1 FOR UPDATE`, sessionID).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && owner != userID) {
		writeAPIError(w, r, 404, "NOT_FOUND", "Session not found", false)
		return
	}
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not retrieve session", true)
		return
	}
	var next int64
	if err = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(sequence_no),0)+1 FROM messages WHERE session_id=$1`, sessionID).Scan(&next); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not sequence message", true)
		return
	}
	userMessageID, err := newID()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create message", false)
		return
	}
	assistantMessageID, err := newID()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not create response", false)
		return
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO messages(id,session_id,user_id,sequence_no,role,content) VALUES($1,$2,$3,$4,'user',$5)`, userMessageID, sessionID, userID, next, in.Content); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not persist message", true)
		return
	}
	// The provider is mock-only in this milestone; no external model calls are made.
	answer, err := h.provider.Complete(r.Context(), in.Content)
	if err != nil {
		writeAPIError(w, r, 503, "MODEL_UNAVAILABLE", "Model provider unavailable", true)
		return
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO messages(id,session_id,user_id,sequence_no,role,content) VALUES($1,$2,$3,$4,'assistant',$5)`, assistantMessageID, sessionID, userID, next+1, answer); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not persist response", true)
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE sessions SET updated_at=now() WHERE id=$1 AND user_id=$2`, sessionID, userID); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not update session", true)
		return
	}
	auditID, err := newID()
	if err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not prepare audit event", true)
		return
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO audit_events(id,actor_user_id,event_type,resource_type,resource_id,outcome,request_id) VALUES($1,$2,'message.exchange','session',$3,'success',$4)`, auditID, userID, sessionID, requestID(r)); err != nil {
		writeAPIError(w, r, 503, "AUDIT_UNAVAILABLE", "Could not record conversation audit event", true)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeAPIError(w, r, 500, "INTERNAL_ERROR", "Could not commit conversation", true)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user_message_id": userMessageID, "assistant_message_id": assistantMessageID, "status": "complete", "provider": "mock", "response": answer})
}

func (h *coreHandler) writeAudit(r *http.Request, tx pgx.Tx, actorID, eventType, resourceType string, resourceID *string, outcome string) error {
	if tx != nil {
		return h.writeAuditTx(r, tx, actorID, eventType, resourceType, resourceID, outcome)
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if err := h.writeAuditTx(r, tx, actorID, eventType, resourceType, resourceID, outcome); err != nil {
		return err
	}
	return tx.Commit(r.Context())
}

func (h *coreHandler) writeAuditTx(r *http.Request, tx pgx.Tx, actorID, eventType, resourceType string, resourceID *string, outcome string) error {
	auditID, err := newID()
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO audit_events(id,actor_user_id,event_type,resource_type,resource_id,outcome,request_id) VALUES($1,NULLIF($2,'')::uuid,$3,NULLIF($4,''),$5,$6,$7)`, auditID, actorID, eventType, resourceType, resourceID, outcome, requestID(r))
	return err
}

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)
	return id
}
func mustID() string {
	id, err := newID()
	if err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	return id
}
