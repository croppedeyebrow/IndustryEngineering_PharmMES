// 목적: testkit.NewDB 시험 — 시험 DB끼리 서로 안 보이고, 앱 역할 권한이 운영과 같다.
// 기능: DB 둘을 만들어 한쪽에만 테이블을 만들고 다른 쪽에서 안 보이는지, mes_app이 DDL을 못 하는지 확인.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/testkit/db.go, docs/design/09-test-plan.md §5
package testkit

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestPL_Testkit_NewDB_IsIsolated(t *testing.T) {
	ctx := context.Background()
	a, b := NewDB(t), NewDB(t)
	if a.Name == b.Name {
		t.Fatalf("DB 이름이 같음: %s", a.Name)
	}

	admin, err := pgx.Connect(ctx, a.AdminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "CREATE TABLE platform.iso_probe (v int); INSERT INTO platform.iso_probe VALUES (7)"); err != nil {
		t.Fatal(err)
	}

	// a: 앱 역할이 기본 권한으로 읽을 수 있어야 함(0001 ALTER DEFAULT PRIVILEGES)
	var v int
	if err := a.Pool.QueryRow(ctx, "SELECT v FROM platform.iso_probe").Scan(&v); err != nil || v != 7 {
		t.Fatalf("a에서 읽기 실패: v=%d err=%v", v, err)
	}
	// b: 같은 테이블이 없어야 함
	var reg *string
	if err := b.Pool.QueryRow(ctx, "SELECT to_regclass('platform.iso_probe')::text").Scan(&reg); err != nil {
		t.Fatal(err)
	}
	if reg != nil {
		t.Fatalf("b에서 a의 테이블이 보임: %s", *reg)
	}
}

func TestPL_Testkit_AppRoleCannotRunDDL(t *testing.T) {
	db := NewDB(t)
	if _, err := db.Pool.Exec(context.Background(), "CREATE TABLE platform.should_fail (v int)"); err == nil {
		t.Fatal("mes_app이 테이블을 만들 수 있으면 안 됨(DDL은 mes_migrator만)")
	}
}

func TestPL_Testkit_SchemasCreated(t *testing.T) {
	db := NewDB(t)
	var n int
	err := db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_namespace WHERE nspname = ANY($1)`,
		[]string{"platform", "audit", "identity", "signature", "recipe", "batch", "material", "dispensing",
			"equipment", "holdtime", "quality", "deviation", "genealogy", "linesim", "review"}).Scan(&n)
	if err != nil || n != 15 {
		t.Fatalf("스키마 15개 기대, %d (err=%v)", n, err)
	}
}
