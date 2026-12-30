package auth

// The first-admin bootstrap is the only unauthenticated write path in the
// system, so its two load-bearing properties are pinned here rather than left
// to the doc comments:
//
//  1. The window closes permanently after the first user exists. A second
//     claimant must not get admin — that is the whole escalation guard, and it
//     is the property an attacker would go after.
//  2. With auth disabled the whole mechanism is inert *and does not touch the
//     database*. The second half is not decoration: it is what lets the
//     open-access dev/CI posture run with no database attached. The pool in
//     those subtests is nil, so "touched the database" is equivalent to
//     "panicked" — the counterexample leg is built into the fixture.
//
// The transaction-scoped advisory lock gets its own deterministic probe
// (TestCreateFirstAdmin_SerialisedByAdvisoryLock) because the race it prevents
// is timing-dependent and a "run two goroutines and see" test would not
// reliably go red without it.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/testenv"
)

// authTestPool connects to a real PostgreSQL and hands back a pool.
//
// Skips (never fails) when TEST_DATABASE_DSN is unset (REV-21 contract,
// pkg/testenv/dbenv.go): this package's other tests are pure unit tests,
// and `go test ./...` must stay green on a machine with no PostgreSQL —
// but the skip is now explicit and counted, not silent. When the DSN *is*
// set and unreachable, the test fails loud.
func authTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testenv.OpenPoolForTest(t)
	ctx := context.Background()
	// The property under test is "the users table is empty", so an absent users
	// table is a missing migration — not a defect in this package. Skip.
	var reg *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass('users')::text`).Scan(&reg); err != nil || reg == nil {
		t.Skipf("skipping: users table not present (run the migrations)")
	}
	return pool
}

// requireEmptyUsers insists the window is open before the test starts, and
// cleans back to that state afterwards.
//
// This is the "前置与断言同源" case: the assertion is *about* the empty-table
// state, so the fixture must establish exactly that state rather than something
// merely correlated with it. It is also non-destructive by construction — it
// only ever deletes rows written after the baseline, and it refuses to run at
// all if the table already has rows (someone else's accounts).
//
// Returns the baseline id: cleanup scopes to `id > baseline` (A1, 2026-12-12:
// no more unscoped DELETE FROM users in tests).
func requireEmptyUsers(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	ctx := context.Background()
	var n int
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n))
	if n != 0 {
		t.Skipf("skipping: users table already holds %d rows; the bootstrap window is already closed on this database", n)
	}
	var baseline int64
	require.NoError(t, pool.QueryRow(ctx, `SELECT COALESCE(MAX(id), 0) FROM users`).Scan(&baseline))
	// 起点为空（上面已断言），所以基线之后的行只可能是本用例写的。
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM users WHERE id > $1`, baseline); err != nil {
			t.Logf("cleanup: failed to empty users written by this test: %v", err)
		}
	})
	return baseline
}

// ── auth disabled: inert, and no database needed ─────────────────────

func TestBootstrapRequired_AuthDisabled_DoesNotTouchDB(t *testing.T) {
	t.Parallel()
	svc := NewService(nil, Config{}) // nil pool is the point of this test
	require.False(t, svc.Enabled())

	ctx := context.Background()
	var (
		got bool
		err error
	)
	require.NotPanics(t, func() { got, err = svc.BootstrapRequired(ctx) },
		"auth 关闭时不得查询数据库：本测试的 pool 是 nil，碰了就 panic")
	require.NoError(t, err)
	assert.False(t, got, "open-access 实例没有「首个管理员」这回事")
}

func TestCreateFirstAdmin_AuthDisabled_Closed(t *testing.T) {
	t.Parallel()
	svc := NewService(nil, Config{})
	require.False(t, svc.Enabled())

	ctx := context.Background()
	var err error
	require.NotPanics(t, func() { _, err = svc.CreateFirstAdmin(ctx, "admin", "hunter2hunter2") },
		"auth 关闭时不得查询数据库：pool 是 nil")
	assert.ErrorIs(t, err, ErrBootstrapClosed,
		"open-access 实例不得通过 bootstrap 造出管理员")
}

// ── the escalation guard ─────────────────────────────────────────────

func TestCreateFirstAdmin_OnlyOnce(t *testing.T) {
	pool := authTestPool(t)
	requireEmptyUsers(t, pool)

	svc := NewService(pool, Config{JWTSecret: []byte("test-secret")})
	ctx := context.Background()

	// Positive evidence: the endpoint works — a first admin appears.
	require.True(t, mustBootstrapRequired(t, svc), "空表时窗口应当开着")

	first, err := svc.CreateFirstAdmin(ctx, "first-admin", "s3cret-password")
	require.NoError(t, err, "空表上的首次 bootstrap 必须成功")
	require.NotNil(t, first)
	assert.Equal(t, RoleAdmin, first.Role)
	assert.NotZero(t, first.ID)
	assert.NotEqual(t, "s3cret-password", first.PasswordHash, "密码不得明文落库")

	// The window is now shut, and the *flip* is caused by the row rather than
	// by a cached flag: read it back from the database.
	assert.False(t, mustBootstrapRequired(t, svc), "已有用户后窗口必须关闭")

	// Counterexample leg: a second claimant must NOT get admin.
	second, err := svc.CreateFirstAdmin(ctx, "second-admin", "another-password")
	assert.ErrorIs(t, err, ErrBootstrapClosed,
		"第二个申请者必须被拒 —— 这正是提权护栏")
	assert.Nil(t, second)

	var n int
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n))
	assert.Equal(t, 1, n, "被拒的申请者不得留下第二行")

	// And the shut state is durable, not a one-shot: a third attempt also fails.
	_, err = svc.CreateFirstAdmin(ctx, "third-admin", "yet-another-pw")
	assert.ErrorIs(t, err, ErrBootstrapClosed)

	// Finally, prove the gate keys off the table rather than off "we already
	// tried once": remove only the row this test created and the window reopens.
	_, err = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, first.ID)
	require.NoError(t, err)
	assert.True(t, mustBootstrapRequired(t, svc), "删掉本用例创建的用户后窗口应当重新打开")
}

// TestCreateFirstAdmin_SerialisedByAdvisoryLock pins the *mechanism*, not the
// outcome: holding the documented lock key from another session must block
// CreateFirstAdmin until that session lets go.
//
// The "two goroutines, count the winners" version of this test would pass with
// or without the lock — the in-transaction COUNT(*) already decides that — so it
// would be a guard that cannot fail. Blocking, by contrast, can only happen if
// the same lock key is actually taken.
//
// Why we observe pg_stat_activity instead of a fixed 500ms sleep
// (CORE-AUTH-BOOTSTRAP-LOCK-GUARD): CreateFirstAdmin hashes the password with
// bcrypt BEFORE taking pg_advisory_xact_lock (auth.go keeps bcrypt outside the
// critical section on purpose). Under `-race`, bcrypt(cost 12) alone takes ~3.4s,
// so "still running after 500ms" passes inside bcrypt even if the lock is
// removed — a false-green guard. Instead we wait until a backend other than the
// holder is actually blocked on an advisory lock in pg_advisory_xact_lock, and
// re-check right before releasing that it is still blocked there. Removing the
// lock prevents that state from occurring: done fires first and the test fails.
func TestCreateFirstAdmin_SerialisedByAdvisoryLock(t *testing.T) {
	pool := authTestPool(t)
	requireEmptyUsers(t, pool)

	svc := NewService(pool, Config{JWTSecret: []byte("test-secret")})
	ctx := context.Background()

	// Session A takes the lock and holds it inside an open transaction.
	holder, err := pool.Begin(ctx)
	require.NoError(t, err)
	_, err = holder.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLockKey)
	require.NoError(t, err)
	var holderPID int
	require.NoError(t, holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID))

	released := false
	release := func() {
		if released {
			return
		}
		released = true
		require.NoError(t, holder.Rollback(ctx))
	}
	defer release()

	type result struct {
		user *User
		err  error
	}
	done := make(chan result, 1)
	go func() {
		u, err := svc.CreateFirstAdmin(context.Background(), "blocked-admin", "s3cret-password")
		done <- result{u, err}
	}()

	const lockQuerySQL = `SELECT pg_advisory_xact_lock($1)`
	// COALESCE(..., 0) returns a single int row without ErrNoRows handling.
	findWaitingSQL := `
		SELECT COALESCE((
			SELECT pid FROM pg_stat_activity
			WHERE pid <> $1 AND wait_event_type = 'Lock' AND wait_event = 'advisory'
			  AND query = $2
			ORDER BY pid LIMIT 1
		), 0)`

	deadline := time.Now().Add(30 * time.Second)
	var blockedPID int
	observed := false
	for time.Now().Before(deadline) {
		select {
		case r := <-done:
			t.Fatalf("CreateFirstAdmin 没有等锁就返回了 (err=%v)；"+
				"说明它没有取 bootstrapLockKey(%d) 这把事务级咨询锁", r.err, bootstrapLockKey)
		default:
		}
		require.NoError(t, pool.QueryRow(ctx, findWaitingSQL, holderPID, lockQuerySQL).Scan(&blockedPID))
		if blockedPID != 0 {
			// Close the observation race: confirm neither `done` nor the lock
			// wait disappeared between polling and asserting.
			select {
			case r := <-done:
				t.Fatalf("刚观测到锁等待 CreateFirstAdmin 就返回了（锁未真正阻塞，err=%v）", r.err)
			default:
			}
			var stillBlocked int
			require.NoError(t, pool.QueryRow(ctx,
				`SELECT count(*) FROM pg_stat_activity WHERE pid = $1 AND wait_event_type = 'Lock' AND wait_event = 'advisory'`,
				blockedPID).Scan(&stillBlocked))
			require.Equal(t, 1, stillBlocked, "放行前观测到的后端必须仍处于 advisory 锁等待态")
			observed = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !observed {
		select {
		case r := <-done:
			t.Fatalf("30s 内未观测到锁等待，CreateFirstAdmin 随后自行返回 (err=%v)", r.err)
		default:
		}
		t.Fatal("30s 内未在 pg_stat_activity 观测到 CreateFirstAdmin 阻塞在 advisory 锁上（也未返回）")
	}

	release()

	select {
	case r := <-done:
		// 走到这里说明调用方确实阻塞在持有者会话的锁上；bcrypt 在取锁前已完成，
		// 放行后只剩 count + insert 事务收尾，给 30s 调度余量抗满载调度抖动。
		require.NoError(t, r.err, "放开锁之后必须成功")
		require.NotNil(t, r.user)
		assert.Equal(t, RoleAdmin, r.user.Role)
	case <-time.After(30 * time.Second):
		t.Fatal("放开锁之后 CreateFirstAdmin 仍未返回（30s 收尾超时）")
	}
}

func mustBootstrapRequired(t *testing.T, svc *Service) bool {
	t.Helper()
	need, err := svc.BootstrapRequired(context.Background())
	require.NoError(t, err)
	return need
}

// The sentinel must stay distinguishable from "any error": the HTTP layer maps
// it to 403 and everything else to 500, so a wrapped or replaced value would
// silently turn a refusal into a server error.
func TestErrBootstrapClosed_IsMatchableThroughWrapping(t *testing.T) {
	t.Parallel()
	wrapped := errors.Join(errors.New("context"), ErrBootstrapClosed)
	assert.ErrorIs(t, wrapped, ErrBootstrapClosed)
}
