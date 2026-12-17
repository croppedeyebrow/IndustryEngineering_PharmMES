// 목적: WithTx 트랜잭션 헬퍼 시험 — 성공 시 커밋, 에러·패닉 시 롤백.
// 기능: testkit.NewDB의 시험 DB에서 연결 1개짜리 풀로 임시 테이블을 써서 확인(mes_app은 DDL 권한이 없지만 TEMP는 가능).
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/db/tx.go, internal/testkit/db.go
package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_PharmMES/internal/testkit"
)

// singleConnPool은 임시 테이블이 보이도록 연결 1개로 고정한 풀이다.
func singleConnPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	tdb := testkit.NewDB(t)
	cfg, err := pgxpool.ParseConfig(tdb.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns, cfg.MinConns = 1, 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(context.Background(), "CREATE TEMP TABLE t (v int)"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func count(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM t").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPL_WithTx_CommitsOnSuccess(t *testing.T) {
	pool := singleConnPool(t)
	err := db.WithTx(context.Background(), pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), "INSERT INTO t VALUES (1)")
		return err
	})
	if err != nil || count(t, pool) != 1 {
		t.Fatalf("err=%v count=%d", err, count(t, pool))
	}
}

func TestPL_WithTx_RollsBackOnError(t *testing.T) {
	pool := singleConnPool(t)
	want := errors.New("업무 규칙 위반")
	err := db.WithTx(context.Background(), pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(context.Background(), "INSERT INTO t VALUES (1)"); err != nil {
			return err
		}
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("원래 에러를 돌려줘야 함: %v", err)
	}
	if n := count(t, pool); n != 0 {
		t.Fatalf("롤백돼야 함: count=%d", n)
	}
}

func TestPL_WithTx_RollsBackOnPanic(t *testing.T) {
	pool := singleConnPool(t)
	func() {
		defer func() {
			if recover() == nil {
				t.Error("패닉은 다시 던져야 함")
			}
		}()
		_ = db.WithTx(context.Background(), pool, func(tx pgx.Tx) error {
			_, _ = tx.Exec(context.Background(), "INSERT INTO t VALUES (1)")
			panic("boom")
		})
	}()
	if n := count(t, pool); n != 0 {
		t.Fatalf("롤백돼야 함: count=%d", n)
	}
}
