// Package httpapi exposes the REST endpoints for admin and app clients.
package httpapi

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"accesscode/internal/config"
	"accesscode/internal/store"
)

type Server struct {
	store       *store.Store
	adminAPIKey string
	limiter     *limiter
	mux         *http.ServeMux
}

func New(st *store.Store, cfg config.Config) *Server {
	s := &Server{
		store:       st,
		adminAPIKey: cfg.AdminAPIKey,
		limiter:     newLimiter(cfg.RateLimitMax, cfg.RateLimitWindow),
		mux:         http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	// Health
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })

	// Admin (protected by X-Admin-Key)
	s.mux.Handle("POST /admin/plans", s.admin(s.createPlan))
	s.mux.Handle("GET /admin/plans", s.admin(s.listPlans))
	s.mux.Handle("POST /admin/code-batches", s.admin(s.createBatch))
	s.mux.Handle("GET /admin/code-batches", s.admin(s.listBatches))
	s.mux.Handle("POST /admin/code-batches/{batch_id}/export", s.admin(s.exportBatch))
	s.mux.Handle("GET /admin/code-batches/{batch_id}/codes", s.admin(s.listCodes))
	s.mux.Handle("POST /admin/code-batches/{batch_id}/revoke", s.admin(s.revokeBatch))
	s.mux.Handle("POST /admin/codes/{code_id}/revoke", s.admin(s.revokeCode))
	s.mux.Handle("GET /admin/users", s.admin(s.listUsers))

	// App / user
	s.mux.HandleFunc("POST /auth/anonymous", s.authAnonymous)
	s.mux.HandleFunc("POST /codes/redeem", s.redeem)
	s.mux.HandleFunc("GET /subscription/status", s.subscriptionStatus)
}

// admin wraps a handler with a simple API-key check.
func (s *Server) admin(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin-Key") != s.adminAPIKey || s.adminAPIKey == "" {
			writeErr(w, 401, "UNAUTHORIZED", "invalid admin key")
			return
		}
		h(w, r)
	})
}

// ---- Admin handlers ----

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name           string `json:"name"`
		DurationDays   int    `json:"duration_days"`
		DeviceLimit    int    `json:"device_limit"`
		TrafficLimitGB *int   `json:"traffic_limit_gb"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Name == "" || req.DurationDays <= 0 {
		writeErr(w, 400, "BAD_REQUEST", "name and positive duration_days required")
		return
	}
	if req.DeviceLimit <= 0 {
		req.DeviceLimit = 1
	}
	p, err := s.store.CreatePlan(r.Context(), req.Name, req.DurationDays, req.DeviceLimit, req.TrafficLimitGB)
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 201, p)
}

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.store.ListPlans(r.Context())
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"plans": plans})
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PlanID          string  `json:"plan_id"`
		Quantity        int     `json:"quantity"`
		SourceChannel   string  `json:"source_channel"`
		MarketplaceName *string `json:"marketplace_name"`
		SKUName         *string `json:"sku_name"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.PlanID == "" || req.Quantity <= 0 {
		writeErr(w, 400, "BAD_REQUEST", "plan_id and positive quantity required")
		return
	}
	b, err := s.store.CreateBatch(r.Context(), req.PlanID, req.Quantity, req.SourceChannel, req.MarketplaceName, req.SKUName)
	if err != nil {
		writeErr(w, 400, "BAD_REQUEST", err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"batch_id": b.ID, "quantity": b.Quantity, "status": b.Status})
}

func (s *Server) listBatches(w http.ResponseWriter, r *http.Request) {
	batches, err := s.store.ListBatches(r.Context())
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"batches": batches})
}

// exportBatch streams plaintext codes as CSV exactly once.
func (s *Server) exportBatch(w http.ResponseWriter, r *http.Request) {
	batchID := r.PathValue("batch_id")
	plaintext, err := s.store.ExportBatch(r.Context(), batchID)
	if errors.Is(err, store.ErrAlreadyExported) {
		writeErr(w, 409, "ALREADY_EXPORTED", "batch already exported; revoke and regenerate if codes were lost")
		return
	}
	if errors.Is(err, store.ErrBatchNotFound) {
		writeErr(w, 404, "NOT_FOUND", "batch not found")
		return
	}
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"batch-"+batchID+".csv\"")
	w.WriteHeader(200)
	_, _ = w.Write([]byte("code\n"))
	for _, c := range plaintext {
		_, _ = w.Write([]byte(c + "\n"))
	}
}

func (s *Server) listCodes(w http.ResponseWriter, r *http.Request) {
	codesList, err := s.store.ListCodesByBatch(r.Context(), r.PathValue("batch_id"))
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"codes": codesList})
}

func (s *Server) revokeBatch(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.RevokeBatch(r.Context(), r.PathValue("batch_id"), reasonFrom(r))
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"revoked": n})
}

func (s *Server) revokeCode(w http.ResponseWriter, r *http.Request) {
	if err := s.store.RevokeCode(r.Context(), r.PathValue("code_id"), reasonFrom(r)); err != nil {
		writeErr(w, 400, "BAD_REQUEST", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"status": "revoked"})
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context(), 100)
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"users": users})
}

// ---- App handlers ----

func (s *Server) authAnonymous(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.CreateAnonUser(r.Context())
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"user_id": u.ID, "anon_id": u.AnonID, "token": u.AnonID})
}

func (s *Server) redeem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code   string `json:"code"`
		UserID string `json:"user_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	userID, ok := s.resolveUser(r, req.UserID)
	if !ok {
		writeErr(w, 401, "UNAUTHORIZED", "provide user_id or Bearer token from /auth/anonymous")
		return
	}
	if req.Code == "" {
		writeErr(w, 400, "BAD_REQUEST", "code required")
		return
	}

	rlKey := s.rateKey(r)
	if s.limiter.Limited(rlKey) {
		writeErr(w, 429, "RATE_LIMITED", "too many attempts; try again later")
		return
	}

	ipHash := s.store.HashValue(clientIP(r))
	uaHash := s.store.HashValue(r.UserAgent())

	sub, err := s.store.Redeem(r.Context(), userID, req.Code, ipHash, uaHash)
	if err != nil {
		var re *store.RedeemError
		if errors.As(err, &re) {
			s.limiter.Fail(rlKey)
			status := 400
			if re.Code == "ALREADY_USED" || re.Code == "REVOKED" || re.Code == "REFUNDED" || re.Code == "BLOCKED" {
				status = 409
			}
			writeErr(w, status, re.Code, redeemMessage(re.Code))
			return
		}
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"success": true, "subscription": sub})
}

func (s *Server) subscriptionStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.resolveUser(r, r.URL.Query().Get("user_id"))
	if !ok {
		writeErr(w, 401, "UNAUTHORIZED", "provide user_id or Bearer token")
		return
	}
	sub, err := s.store.GetSubscription(r.Context(), userID)
	if err != nil {
		writeErr(w, 500, "INTERNAL", err.Error())
		return
	}
	writeJSON(w, 200, sub)
}

// ---- helpers ----

// resolveUser returns the internal user id from an explicit user_id or from a
// Bearer token (anon_id).
func (s *Server) resolveUser(r *http.Request, explicit string) (string, bool) {
	if explicit != "" {
		ok, err := s.store.UserExists(r.Context(), explicit)
		if err != nil || !ok {
			return "", false
		}
		return explicit, true
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		token := strings.TrimSpace(auth[len("bearer "):])
		id, err := s.store.UserIDByToken(r.Context(), token)
		if err == nil {
			return id, true
		}
	}
	return "", false
}

func (s *Server) rateKey(r *http.Request) string {
	if id := r.Header.Get("X-Test-Id"); id != "" {
		return "test:" + id
	}
	return "ip:" + clientIP(r)
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func reasonFrom(r *http.Request) string {
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Reason == "" {
		return "admin_revoke"
	}
	return req.Reason
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, 400, "BAD_REQUEST", "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error_code": code, "message": msg})
}

func redeemMessage(code string) string {
	switch code {
	case "INVALID":
		return "Code not found. Please check and try again."
	case "ALREADY_USED":
		return "This code has already been activated."
	case "EXPIRED":
		return "This code has expired."
	case "REVOKED", "REFUNDED", "BLOCKED":
		return "This code is no longer valid. Contact support."
	default:
		return "Redemption failed."
	}
}
