package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"accesscode/internal/config"
	"accesscode/internal/store"
)

const seedPlanID = "00000000-0000-0000-0000-000000000001"

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run HTTP integration tests")
	}
	cfg := config.Config{
		DatabaseURL:     dsn,
		AdminAPIKey:     "test-admin",
		PepperLookup:    []byte("http-lookup"),
		PepperHash:      []byte("http-hash"),
		SealSecret:      "http-seal",
		RateLimitMax:    3,
		RateLimitWindow: time.Minute,
	}
	st, err := store.New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = st.Pool().Exec(context.Background(),
		`TRUNCATE subscriptions, redemption_events, access_codes, code_batches, audit_logs, users RESTART IDENTITY CASCADE`)
	srv := httptest.NewServer(New(st, cfg).Handler())
	t.Cleanup(func() { srv.Close(); st.Close() })
	return srv
}

func TestFullHTTPFlow(t *testing.T) {
	srv := newTestServer(t)

	// 1. Admin creates a batch of 5 codes.
	var batch struct {
		BatchID string `json:"batch_id"`
	}
	doJSON(t, srv, "POST", "/admin/code-batches", adminHdr(),
		map[string]any{"plan_id": seedPlanID, "quantity": 5}, &batch, 201)
	if batch.BatchID == "" {
		t.Fatal("no batch id")
	}

	// 2. Export plaintext (once).
	codesText := doCSV(t, srv, "POST", "/admin/code-batches/"+batch.BatchID+"/export", adminHdr(), 200)
	lines := nonEmptyLines(codesText)
	if len(lines) != 6 { // header + 5
		t.Fatalf("expected header + 5 codes, got %d lines", len(lines))
	}
	codeList := lines[1:]

	// 2b. Second export must fail.
	doStatus(t, srv, "POST", "/admin/code-batches/"+batch.BatchID+"/export", adminHdr(), 409)

	// 3. Create anonymous user.
	var auth struct {
		Token string `json:"token"`
	}
	doJSON(t, srv, "POST", "/auth/anonymous", nil, nil, &auth, 201)
	if auth.Token == "" {
		t.Fatal("no token")
	}
	bearer := map[string]string{"Authorization": "Bearer " + auth.Token}

	// 4. Redeem first code.
	var redeem struct {
		Success      bool `json:"success"`
		Subscription struct {
			Status      string    `json:"status"`
			ActiveUntil time.Time `json:"active_until"`
		} `json:"subscription"`
	}
	doJSON(t, srv, "POST", "/codes/redeem", bearer, map[string]any{"code": codeList[0]}, &redeem, 200)
	if !redeem.Success || redeem.Subscription.Status != "active" {
		t.Fatalf("redeem not active: %+v", redeem)
	}
	first := redeem.Subscription.ActiveUntil

	// 5. Status check.
	var status struct {
		Status   string `json:"status"`
		PlanName string `json:"plan_name"`
	}
	doJSON(t, srv, "GET", "/subscription/status", bearer, nil, &status, 200)
	if status.Status != "active" || status.PlanName != "30 Day Access" {
		t.Fatalf("unexpected status: %+v", status)
	}

	// 6. Redeem the SAME code again -> 409 ALREADY_USED.
	doStatus(t, srv, "POST", "/codes/redeem", bearer, 409, map[string]any{"code": codeList[0]})

	// 7. Redeem a SECOND code -> extends subscription.
	doJSON(t, srv, "POST", "/codes/redeem", bearer, map[string]any{"code": codeList[1]}, &redeem, 200)
	if !redeem.Subscription.ActiveUntil.After(first) {
		t.Fatalf("second code did not extend: %v vs %v", redeem.Subscription.ActiveUntil, first)
	}
}

func TestHTTPRateLimit(t *testing.T) {
	srv := newTestServer(t)

	var auth struct {
		Token string `json:"token"`
	}
	doJSON(t, srv, "POST", "/auth/anonymous", nil, nil, &auth, 201)
	hdr := map[string]string{
		"Authorization": "Bearer " + auth.Token,
		"X-Test-Id":     "ratelimit-1",
	}
	// Max is 3 failures; the 4th attempt should be RATE_LIMITED (429).
	for i := 0; i < 3; i++ {
		doStatus(t, srv, "POST", "/codes/redeem", hdr, 400, map[string]any{"code": "RUVA-ZZZZZ-ZZZZZ-ZZZZZ"})
	}
	doStatus(t, srv, "POST", "/codes/redeem", hdr, 429, map[string]any{"code": "RUVA-ZZZZZ-ZZZZZ-ZZZZZ"})
}

// ---- HTTP helpers ----

func adminHdr() map[string]string { return map[string]string{"X-Admin-Key": "test-admin"} }

func doJSON(t *testing.T, srv *httptest.Server, method, path string, hdr map[string]string, body, out any, wantStatus int) {
	t.Helper()
	resp := do(t, srv, method, path, hdr, body)
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("%s %s: status %d (want %d): %s", method, path, resp.StatusCode, wantStatus, b)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
}

func doStatus(t *testing.T, srv *httptest.Server, method, path string, hdr map[string]string, wantStatus int, body ...any) {
	t.Helper()
	var b any
	if len(body) > 0 {
		b = body[0]
	}
	resp := do(t, srv, method, path, hdr, b)
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		rb, _ := io.ReadAll(resp.Body)
		t.Fatalf("%s %s: status %d (want %d): %s", method, path, resp.StatusCode, wantStatus, rb)
	}
}

func doCSV(t *testing.T, srv *httptest.Server, method, path string, hdr map[string]string, wantStatus int) string {
	t.Helper()
	resp := do(t, srv, method, path, hdr, nil)
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: status %d (want %d)", method, path, resp.StatusCode, wantStatus)
	}
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func do(t *testing.T, srv *httptest.Server, method, path string, hdr map[string]string, body any) *http.Response {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		buf, _ := json.Marshal(body)
		rdr = bytes.NewReader(buf)
	}
	req, err := http.NewRequest(method, srv.URL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}
