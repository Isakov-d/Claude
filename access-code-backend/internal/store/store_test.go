package store

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"accesscode/internal/codes"
	"accesscode/internal/config"
)

const seedPlanID = "00000000-0000-0000-0000-000000000001"

var (
	testStore    *Store
	testPepperLU = []byte("test-lookup-pepper")
	testPepperH  = []byte("test-hash-pepper")
)

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn != "" {
		cfg := config.Config{
			DatabaseURL:     dsn,
			AdminAPIKey:     "test",
			PepperLookup:    testPepperLU,
			PepperHash:      testPepperH,
			SealSecret:      "test-seal-secret",
			RateLimitMax:    3,
			RateLimitWindow: time.Minute,
		}
		st, err := New(context.Background(), cfg)
		if err != nil {
			panic(err)
		}
		testStore = st
	}
	os.Exit(m.Run())
}

func requireDB(t *testing.T) {
	t.Helper()
	if testStore == nil {
		t.Skip("set TEST_DATABASE_URL to run integration tests")
	}
	// Clean slate for each test (keep seeded plans).
	_, err := testStore.pool.Exec(context.Background(),
		`TRUNCATE subscriptions, redemption_events, access_codes, code_batches, audit_logs, users RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func TestBatchGenerationCount(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 10, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.Quantity != 10 {
		t.Fatalf("quantity = %d", b.Quantity)
	}
	rows, err := testStore.ListCodesByBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10 {
		t.Fatalf("expected 10 codes, got %d", len(rows))
	}
}

func TestCodesAreUnique(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 200, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var distinct int
	if err := testStore.pool.QueryRow(ctx,
		`SELECT count(DISTINCT lookup_index) FROM access_codes WHERE batch_id=$1::uuid`, b.ID).Scan(&distinct); err != nil {
		t.Fatal(err)
	}
	if distinct != 200 {
		t.Fatalf("expected 200 distinct lookup indexes, got %d", distinct)
	}
}

func TestPlaintextNotStored(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 5, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := testStore.ExportBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(plaintext) != 5 {
		t.Fatalf("expected 5 codes, got %d", len(plaintext))
	}
	// After export, no sealed copy remains -> plaintext is unrecoverable.
	var sealedRemaining int
	if err := testStore.pool.QueryRow(ctx,
		`SELECT count(*) FROM access_codes WHERE batch_id=$1::uuid AND code_sealed IS NOT NULL`, b.ID).Scan(&sealedRemaining); err != nil {
		t.Fatal(err)
	}
	if sealedRemaining != 0 {
		t.Fatalf("sealed copies still present after export: %d", sealedRemaining)
	}
	// No text column contains a full plaintext code.
	for _, pt := range plaintext {
		var hits int
		if err := testStore.pool.QueryRow(ctx,
			`SELECT count(*) FROM access_codes WHERE masked_code=$1 OR code_prefix=$1`, pt).Scan(&hits); err != nil {
			t.Fatal(err)
		}
		if hits != 0 {
			t.Fatalf("plaintext %s found in a stored column", pt)
		}
		// But the code is still resolvable by its keyed lookup index.
		norm := codes.Normalize(pt)
		li := codes.HMAC(testPepperLU, []byte(norm))
		var found int
		if err := testStore.pool.QueryRow(ctx,
			`SELECT count(*) FROM access_codes WHERE lookup_index=$1`, li).Scan(&found); err != nil {
			t.Fatal(err)
		}
		if found != 1 {
			t.Fatalf("code not resolvable by lookup index: %s", pt)
		}
	}
}

func TestExportOnce(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 3, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testStore.ExportBatch(ctx, b.ID); err != nil {
		t.Fatalf("first export should succeed: %v", err)
	}
	_, err = testStore.ExportBatch(ctx, b.ID)
	if err != ErrAlreadyExported {
		t.Fatalf("second export should fail with ErrAlreadyExported, got %v", err)
	}
}

func TestRedeemCreatesSubscription(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	code := mustOneCode(t)
	user := mustUser(t)

	sub, err := testStore.Redeem(ctx, user, code, nil, nil)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if sub.Status != "active" {
		t.Fatalf("status = %s", sub.Status)
	}
	want := time.Now().UTC().AddDate(0, 0, 30)
	if diff := sub.ActiveUntil.Sub(want); diff > time.Minute || diff < -time.Minute {
		t.Fatalf("active_until %v not ~30 days out", sub.ActiveUntil)
	}
	if sub.DeviceLimit != 2 {
		t.Fatalf("device_limit = %d, want 2", sub.DeviceLimit)
	}
}

func TestDoubleRedemptionFails(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	code := mustOneCode(t)
	user := mustUser(t)

	if _, err := testStore.Redeem(ctx, user, code, nil, nil); err != nil {
		t.Fatalf("first redeem: %v", err)
	}
	_, err := testStore.Redeem(ctx, user, code, nil, nil)
	re, ok := err.(*RedeemError)
	if !ok || re.Code != "ALREADY_USED" {
		t.Fatalf("expected ALREADY_USED, got %v", err)
	}
}

func TestSecondCodeExtendsSubscription(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 2, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := testStore.ExportBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	user := mustUser(t)

	sub1, err := testStore.Redeem(ctx, user, plain[0], nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sub2, err := testStore.Redeem(ctx, user, plain[1], nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	diff := sub2.ActiveUntil.Sub(sub1.ActiveUntil)
	// Second 30-day code should add ~30 days.
	if diff < 29*24*time.Hour || diff > 31*24*time.Hour {
		t.Fatalf("expected ~30 day extension, got %v", diff)
	}
}

func TestRevokedCodeCannotRedeem(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	b, err := testStore.CreateBatch(ctx, seedPlanID, 1, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := testStore.ExportBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := testStore.ListCodesByBatch(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.RevokeCode(ctx, rows[0].ID, "test"); err != nil {
		t.Fatal(err)
	}
	user := mustUser(t)
	_, err = testStore.Redeem(ctx, user, plain[0], nil, nil)
	re, ok := err.(*RedeemError)
	if !ok || re.Code != "REVOKED" {
		t.Fatalf("expected REVOKED, got %v", err)
	}
}

func TestInvalidCodeRecordsFailure(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	user := mustUser(t)
	_, err := testStore.Redeem(ctx, user, "RUVA-AAAAA-AAAAA-AAAAA", nil, nil)
	re, ok := err.(*RedeemError)
	if !ok || re.Code != "INVALID" {
		t.Fatalf("expected INVALID, got %v", err)
	}
	var failures int
	if err := testStore.pool.QueryRow(ctx,
		`SELECT count(*) FROM redemption_events WHERE success=false AND failure_reason='INVALID'`).Scan(&failures); err != nil {
		t.Fatal(err)
	}
	if failures < 1 {
		t.Fatal("expected a failure event to be recorded")
	}
}

// TestConcurrentRedemptionSingleWinner proves the row lock prevents double-spend.
func TestConcurrentRedemptionSingleWinner(t *testing.T) {
	requireDB(t)
	ctx := context.Background()
	code := mustOneCode(t)
	u1, u2 := mustUser(t), mustUser(t)

	var wg sync.WaitGroup
	results := make([]error, 2)
	users := []string{u1, u2}
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			_, results[i] = testStore.Redeem(ctx, users[i], code, nil, nil)
		}(i)
	}
	wg.Wait()

	success := 0
	for _, e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly 1 winner, got %d", success)
	}
}

// ---- helpers ----

func mustUser(t *testing.T) string {
	t.Helper()
	u, err := testStore.CreateAnonUser(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// mustOneCode creates a 1-code batch, exports it, and returns the plaintext.
func mustOneCode(t *testing.T) string {
	t.Helper()
	b, err := testStore.CreateBatch(context.Background(), seedPlanID, 1, "marketplace", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := testStore.ExportBatch(context.Background(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	return plain[0]
}
