// Package store contains all database access: schema migration, code-batch
// generation, one-time export, redemption, subscriptions, and admin lookups.
package store

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"accesscode/internal/codes"
	"accesscode/internal/config"
	"accesscode/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// redeemableStatuses are the access-code statuses that may be redeemed.
var redeemableStatuses = map[string]bool{
	"generated": true,
	"exported":  true,
	"listed":    true,
}

var (
	// ErrAlreadyExported is returned when a batch export is attempted twice.
	ErrAlreadyExported = errors.New("batch already exported or not exportable")
	// ErrBatchNotFound / ErrCodeNotFound for missing entities.
	ErrBatchNotFound = errors.New("batch not found")
)

// RedeemError carries a stable machine-readable code for redemption failures.
type RedeemError struct{ Code string }

func (e *RedeemError) Error() string { return "redeem failed: " + e.Code }

// Store wraps a connection pool plus the server-side secrets.
type Store struct {
	pool         *pgxpool.Pool
	pepperLookup []byte
	pepperHash   []byte
	sealKey      []byte
}

// ---- Models ----

type Plan struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DurationDays   int       `json:"duration_days"`
	DeviceLimit    int       `json:"device_limit"`
	TrafficLimitGB *int      `json:"traffic_limit_gb"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type Batch struct {
	ID              string     `json:"id"`
	Name            *string    `json:"name"`
	PlanID          string     `json:"plan_id"`
	Quantity        int        `json:"quantity"`
	SourceChannel   string     `json:"source_channel"`
	MarketplaceName *string    `json:"marketplace_name"`
	SKUName         *string    `json:"sku_name"`
	Status          string     `json:"status"`
	GeneratedAt     time.Time  `json:"generated_at"`
	ExportedAt      *time.Time `json:"exported_at"`
}

type CodeRow struct {
	ID         string     `json:"id"`
	CodePrefix string     `json:"code_prefix"`
	MaskedCode string     `json:"masked_code"`
	Status     string     `json:"status"`
	RedeemedAt *time.Time `json:"redeemed_at"`
}

type User struct {
	ID        string    `json:"id"`
	AnonID    string    `json:"anon_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Subscription struct {
	Status         string    `json:"status"` // active | expired | none
	PlanName       string    `json:"plan_name"`
	ActiveFrom     time.Time `json:"active_from"`
	ActiveUntil    time.Time `json:"active_until"`
	DeviceLimit    int       `json:"device_limit"`
	TrafficLimitGB *int      `json:"traffic_limit_gb"`
}

// New opens the pool and applies migrations.
func New(ctx context.Context, cfg config.Config) (*Store, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	s := &Store{
		pool:         pool,
		pepperLookup: cfg.PepperLookup,
		pepperHash:   cfg.PepperHash,
		sealKey:      codes.DeriveKey(cfg.SealSecret),
	}
	if err := s.migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() { s.pool.Close() }

// Pool exposes the underlying pool for tests that need raw queries.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// migrateLockKey serializes concurrent migration runners (e.g. parallel test
// binaries) against the same database.
const migrateLockKey int64 = 0x5249564131 // "RIVA1"

// migrate applies every embedded *.sql file once, tracked in schema_migrations.
// A session-level advisory lock guarantees only one process migrates at a time,
// making CREATE TABLE IF NOT EXISTS safe under concurrency.
func (s *Store) migrate(ctx context.Context) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrateLockKey); err != nil {
		return err
	}
	defer conn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, migrateLockKey)

	if _, err := s.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		filename TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && len(e.Name()) > 4 && e.Name()[len(e.Name())-4:] == ".sql" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var exists bool
		if err := s.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sqlBytes, err := migrations.FS.ReadFile(name)
		if err != nil {
			return err
		}
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(filename) VALUES($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// ---- Plans ----

func (s *Store) CreatePlan(ctx context.Context, name string, durationDays, deviceLimit int, trafficGB *int) (Plan, error) {
	var p Plan
	err := s.pool.QueryRow(ctx,
		`INSERT INTO plans (name, duration_days, device_limit, traffic_limit_gb)
		 VALUES ($1,$2,$3,$4)
		 RETURNING id::text, name, duration_days, device_limit, traffic_limit_gb, status, created_at`,
		name, durationDays, deviceLimit, trafficGB).
		Scan(&p.ID, &p.Name, &p.DurationDays, &p.DeviceLimit, &p.TrafficLimitGB, &p.Status, &p.CreatedAt)
	return p, err
}

func (s *Store) ListPlans(ctx context.Context) ([]Plan, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, duration_days, device_limit, traffic_limit_gb, status, created_at
		 FROM plans ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.DurationDays, &p.DeviceLimit, &p.TrafficLimitGB, &p.Status, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---- Batch generation ----

// CreateBatch generates `quantity` codes for the plan, storing only keyed
// hashes plus an AES-sealed copy used for the single export. It never returns
// or persists plaintext.
func (s *Store) CreateBatch(ctx context.Context, planID string, quantity int, sourceChannel string, marketplaceName, skuName *string) (Batch, error) {
	if quantity <= 0 || quantity > 100000 {
		return Batch{}, fmt.Errorf("quantity out of range")
	}
	if sourceChannel == "" {
		sourceChannel = "marketplace"
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Batch{}, err
	}
	defer tx.Rollback(ctx)

	var b Batch
	err = tx.QueryRow(ctx,
		`INSERT INTO code_batches (plan_id, quantity, source_channel, marketplace_name, sku_name, status)
		 VALUES ($1::uuid,$2,$3,$4,$5,'ready')
		 RETURNING id::text, plan_id::text, quantity, source_channel, marketplace_name, sku_name, status, generated_at, exported_at`,
		planID, quantity, sourceChannel, marketplaceName, skuName).
		Scan(&b.ID, &b.PlanID, &b.Quantity, &b.SourceChannel, &b.MarketplaceName, &b.SKUName, &b.Status, &b.GeneratedAt, &b.ExportedAt)
	if err != nil {
		return Batch{}, fmt.Errorf("insert batch: %w", err)
	}

	seen := make(map[string]bool, quantity)
	for i := 0; i < quantity; i++ {
		display, normalized, err := codes.New()
		if err != nil {
			return Batch{}, err
		}
		if seen[normalized] { // astronomically unlikely; regenerate
			i--
			continue
		}
		seen[normalized] = true

		lookup := codes.HMAC(s.pepperLookup, []byte(normalized))
		hash := codes.HMAC(s.pepperHash, []byte(normalized))
		sealed, err := codes.Seal(s.sealKey, []byte(display))
		if err != nil {
			return Batch{}, err
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO access_codes
			 (batch_id, plan_id, lookup_index, code_hash, code_sealed, code_prefix, masked_code, source_channel, status)
			 VALUES ($1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,'generated')`,
			b.ID, planID, lookup, hash, sealed, codes.PrefixOf(display), codes.MaskedOf(display), sourceChannel)
		if err != nil {
			return Batch{}, fmt.Errorf("insert code: %w", err)
		}
	}

	if err := s.audit(ctx, tx, "admin", "batch.created", "code_batch", b.ID, map[string]any{"quantity": quantity, "plan_id": planID}); err != nil {
		return Batch{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Batch{}, err
	}
	return b, nil
}

func (s *Store) ListBatches(ctx context.Context) ([]Batch, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, plan_id::text, quantity, source_channel, marketplace_name, sku_name, status, generated_at, exported_at
		 FROM code_batches ORDER BY generated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Batch
	for rows.Next() {
		var b Batch
		if err := rows.Scan(&b.ID, &b.Name, &b.PlanID, &b.Quantity, &b.SourceChannel, &b.MarketplaceName, &b.SKUName, &b.Status, &b.GeneratedAt, &b.ExportedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// ExportBatch returns the plaintext codes exactly once. It locks the batch row,
// decrypts the sealed codes, then NULLs the sealed column and marks everything
// exported so a second call cannot reveal them again.
func (s *Store) ExportBatch(ctx context.Context, batchID string) ([]string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM code_batches WHERE id=$1::uuid FOR UPDATE`, batchID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBatchNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != "ready" {
		return nil, ErrAlreadyExported
	}

	rows, err := tx.Query(ctx,
		`SELECT code_sealed FROM access_codes
		 WHERE batch_id=$1::uuid AND status='generated' AND code_sealed IS NOT NULL
		 ORDER BY generated_at`, batchID)
	if err != nil {
		return nil, err
	}
	var sealedList [][]byte
	for rows.Next() {
		var sealed []byte
		if err := rows.Scan(&sealed); err != nil {
			rows.Close()
			return nil, err
		}
		sealedList = append(sealedList, sealed)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	plaintext := make([]string, 0, len(sealedList))
	for _, sealed := range sealedList {
		pt, err := codes.Open(s.sealKey, sealed)
		if err != nil {
			return nil, fmt.Errorf("decrypt: %w", err)
		}
		plaintext = append(plaintext, string(pt))
	}

	if _, err := tx.Exec(ctx,
		`UPDATE access_codes SET status='exported', exported_at=now(), code_sealed=NULL
		 WHERE batch_id=$1::uuid AND status='generated'`, batchID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE code_batches SET status='exported', exported_at=now() WHERE id=$1::uuid`, batchID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, tx, "admin", "batch.exported", "code_batch", batchID, map[string]any{"count": len(plaintext)}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return plaintext, nil
}

func (s *Store) ListCodesByBatch(ctx context.Context, batchID string) ([]CodeRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, code_prefix, masked_code, status, redeemed_at
		 FROM access_codes WHERE batch_id=$1::uuid ORDER BY generated_at`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CodeRow
	for rows.Next() {
		var c CodeRow
		if err := rows.Scan(&c.ID, &c.CodePrefix, &c.MaskedCode, &c.Status, &c.RedeemedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RevokeCode revokes a single code that has not been redeemed.
func (s *Store) RevokeCode(ctx context.Context, codeID, reason string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE access_codes SET status='revoked', revoked_at=now(), revoke_reason=$2
		 WHERE id=$1::uuid AND status <> 'redeemed'`, codeID, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("code not found or already redeemed")
	}
	return s.audit(ctx, s.pool, "admin", "code.revoked", "access_code", codeID, map[string]any{"reason": reason})
}

// RevokeBatch revokes all un-redeemed codes in a batch.
func (s *Store) RevokeBatch(ctx context.Context, batchID, reason string) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE access_codes SET status='revoked', revoked_at=now(), revoke_reason=$2
		 WHERE batch_id=$1::uuid AND status <> 'redeemed' AND status <> 'revoked'`, batchID, reason)
	if err != nil {
		return 0, err
	}
	if _, err := s.pool.Exec(ctx, `UPDATE code_batches SET status='revoked' WHERE id=$1::uuid`, batchID); err != nil {
		return 0, err
	}
	if err := s.audit(ctx, s.pool, "admin", "batch.revoked", "code_batch", batchID,
		map[string]any{"reason": reason, "revoked": tag.RowsAffected()}); err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ---- Users ----

func (s *Store) CreateAnonUser(ctx context.Context) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users DEFAULT VALUES RETURNING id::text, anon_id::text, status, created_at`).
		Scan(&u.ID, &u.AnonID, &u.Status, &u.CreatedAt)
	return u, err
}

func (s *Store) ListUsers(ctx context.Context, limit int) ([]User, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, anon_id::text, status, created_at FROM users ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.AnonID, &u.Status, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UserIDByToken resolves a bearer token (the anon_id) to the internal user id.
func (s *Store) UserIDByToken(ctx context.Context, token string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE anon_id=$1::uuid`, token).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("user not found")
	}
	return id, err
}

// UserExists reports whether a user id exists.
func (s *Store) UserExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1::uuid)`, userID).Scan(&exists)
	return exists, err
}

// ---- Redemption ----

// Redeem validates a code and activates/extends the user's subscription in a
// single transaction with a row lock on the code, preventing double-spend.
// Failure events are persisted even though the transaction is rolled back.
func (s *Store) Redeem(ctx context.Context, userID, rawCode string, ipHash, uaHash []byte) (*Subscription, error) {
	normalized := codes.Normalize(rawCode)
	if normalized == "" {
		s.logFailure(ctx, nil, &userID, ipHash, uaHash, "INVALID")
		return nil, &RedeemError{Code: "INVALID"}
	}
	lookup := codes.HMAC(s.pepperLookup, []byte(normalized))
	hash := codes.HMAC(s.pepperHash, []byte(normalized))

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	var codeID, codeStatus, planID string
	var storedHash []byte
	err = tx.QueryRow(ctx,
		`SELECT id::text, code_hash, status, plan_id::text FROM access_codes WHERE lookup_index=$1 FOR UPDATE`,
		lookup).Scan(&codeID, &storedHash, &codeStatus, &planID)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = tx.Rollback(ctx)
		s.logFailure(ctx, nil, &userID, ipHash, uaHash, "INVALID")
		return nil, &RedeemError{Code: "INVALID"}
	}
	if err != nil {
		return nil, err
	}
	// Defense in depth: confirm the keyed hash matches.
	if !hmac.Equal(hash, storedHash) {
		_ = tx.Rollback(ctx)
		s.logFailure(ctx, &codeID, &userID, ipHash, uaHash, "INVALID")
		return nil, &RedeemError{Code: "INVALID"}
	}
	if !redeemableStatuses[codeStatus] {
		reason := failureReasonFor(codeStatus)
		_ = tx.Rollback(ctx)
		s.logFailure(ctx, &codeID, &userID, ipHash, uaHash, reason)
		return nil, &RedeemError{Code: reason}
	}

	// Load plan parameters.
	var durationDays, deviceLimit int
	var trafficGB *int
	var planName string
	if err := tx.QueryRow(ctx,
		`SELECT name, duration_days, device_limit, traffic_limit_gb FROM plans WHERE id=$1::uuid`, planID).
		Scan(&planName, &durationDays, &deviceLimit, &trafficGB); err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	// Lock the user's existing subscription (if any).
	var existingFrom, existingUntil time.Time
	hasSub := true
	err = tx.QueryRow(ctx,
		`SELECT active_from, active_until FROM subscriptions WHERE user_id=$1::uuid FOR UPDATE`, userID).
		Scan(&existingFrom, &existingUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		hasSub = false
	} else if err != nil {
		return nil, err
	}

	var newFrom, newUntil time.Time
	if hasSub && existingUntil.After(now) {
		newFrom = existingFrom                               // keep original start
		newUntil = existingUntil.AddDate(0, 0, durationDays) // stack duration
	} else {
		newFrom = now
		newUntil = now.AddDate(0, 0, durationDays)
	}

	if hasSub {
		_, err = tx.Exec(ctx,
			`UPDATE subscriptions
			 SET plan_id=$2::uuid, active_from=$3, active_until=$4, status='active',
			     source_code_id=$5::uuid, device_limit=$6, traffic_limit_gb=$7, updated_at=now()
			 WHERE user_id=$1::uuid`,
			userID, planID, newFrom, newUntil, codeID, deviceLimit, trafficGB)
	} else {
		_, err = tx.Exec(ctx,
			`INSERT INTO subscriptions
			 (user_id, plan_id, active_from, active_until, status, source_code_id, device_limit, traffic_limit_gb)
			 VALUES ($1::uuid,$2::uuid,$3,$4,'active',$5::uuid,$6,$7)`,
			userID, planID, newFrom, newUntil, codeID, deviceLimit, trafficGB)
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE access_codes SET status='redeemed', redeemed_at=now(), redeemed_by_user_id=$2::uuid
		 WHERE id=$1::uuid`, codeID, userID); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO redemption_events (code_id, user_id, ip_hash, user_agent_hash, success)
		 VALUES ($1::uuid,$2::uuid,$3,$4,true)`, codeID, userID, ipHash, uaHash); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, tx, "user", "code.redeemed", "access_code", codeID, map[string]any{"user_id": userID}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true

	return &Subscription{
		Status:         "active",
		PlanName:       planName,
		ActiveFrom:     newFrom,
		ActiveUntil:    newUntil,
		DeviceLimit:    deviceLimit,
		TrafficLimitGB: trafficGB,
	}, nil
}

// GetSubscription returns the user's subscription status.
func (s *Store) GetSubscription(ctx context.Context, userID string) (*Subscription, error) {
	var sub Subscription
	var planID string
	err := s.pool.QueryRow(ctx,
		`SELECT plan_id::text, active_from, active_until, device_limit, traffic_limit_gb
		 FROM subscriptions WHERE user_id=$1::uuid`, userID).
		Scan(&planID, &sub.ActiveFrom, &sub.ActiveUntil, &sub.DeviceLimit, &sub.TrafficLimitGB)
	if errors.Is(err, pgx.ErrNoRows) {
		return &Subscription{Status: "none"}, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT name FROM plans WHERE id=$1::uuid`, planID).Scan(&sub.PlanName); err != nil {
		return nil, err
	}
	if sub.ActiveUntil.After(time.Now().UTC()) {
		sub.Status = "active"
	} else {
		sub.Status = "expired"
	}
	return &sub, nil
}

// ---- helpers ----

// querier is satisfied by both *pgxpool.Pool and pgx.Tx.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Store) audit(ctx context.Context, q querier, actorType, action, entityType, entityID string, meta map[string]any) error {
	var metaJSON []byte
	if meta != nil {
		b, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		metaJSON = b
	}
	_, err := q.Exec(ctx,
		`INSERT INTO audit_logs (actor_type, action, entity_type, entity_id, metadata)
		 VALUES ($1,$2,$3,$4,$5)`, actorType, action, entityType, entityID, metaJSON)
	return err
}

// logFailure records a failed redemption using the pool (outside any rolled-back tx).
func (s *Store) logFailure(ctx context.Context, codeID, userID *string, ipHash, uaHash []byte, reason string) {
	_, _ = s.pool.Exec(ctx,
		`INSERT INTO redemption_events (code_id, user_id, ip_hash, user_agent_hash, success, failure_reason)
		 VALUES ($1::uuid,$2::uuid,$3,$4,false,$5)`, codeID, userID, ipHash, uaHash, reason)
}

func failureReasonFor(status string) string {
	switch status {
	case "redeemed":
		return "ALREADY_USED"
	case "revoked":
		return "REVOKED"
	case "refunded":
		return "REFUNDED"
	case "expired_unredeemed":
		return "EXPIRED"
	case "blocked":
		return "BLOCKED"
	default:
		return "INVALID"
	}
}

// HashValue is a small helper to HMAC arbitrary request data (IP, UA) with the
// lookup pepper, so we never store raw IPs/user agents.
func (s *Store) HashValue(v string) []byte {
	if v == "" {
		return nil
	}
	return codes.HMAC(s.pepperLookup, []byte(v))
}
