// 목적: 시험마다 깨끗하고 서로 격리된 PostgreSQL DB를 준다(D07 §5 testkit.NewDB).
// 기능: 마이그레이션 파일 해시가 이름에 붙은 템플릿 DB를 한 번 만들고(advisory lock으로 동시 실행 안전),
// 시험마다 CREATE DATABASE … TEMPLATE으로 복제해 mes_app(운영과 같은 권한) 풀을 돌려준다. 시험이 끝나면 복제 DB를 지운다.
// -short에서는 건너뛰고, 그 밖에는 DB에 못 붙으면 실패한다(CI가 조용히 통과하지 않게 — T-PL01 결정 5).
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/testkit/db_test.go, internal/testkit/env.go, db/migrations, docs/design/09-test-plan.md §5
package testkit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // pgx5:// 드라이버
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB는 시험 하나가 쓰는 격리된 데이터베이스다.
type DB struct {
	Name     string        // 데이터베이스 이름
	Pool     *pgxpool.Pool // mes_app 접속 풀(운영과 같은 권한)
	AppURL   string        // mes_app 접속 문자열
	AdminURL string        // mes_migrator 접속 문자열(시험 준비용 DDL에만)
}

const lockKey = 7_100_001 // testkit 템플릿·복제 직렬화용 advisory lock 키

// NewDB는 시험 전용 DB를 만든다.
func NewDB(t testing.TB) *DB {
	t.Helper()
	if testing.Short() {
		t.Skip("DB 시험: -short에서는 건너뜀 (pwsh scripts/task.ps1 test로 실행)")
	}
	loadDotEnv()
	appURL, adminURL := os.Getenv("MES_DB_URL"), os.Getenv("MES_MIGRATOR_URL")
	if appURL == "" || adminURL == "" {
		t.Fatal("testkit: MES_DB_URL·MES_MIGRATOR_URL이 없음 — .env를 만들고 pwsh scripts/task.ps1 up 실행")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("testkit: mes_migrator 접속 실패(DB가 떠 있나? pwsh scripts/task.ps1 up): %v", err)
	}
	defer func() { _ = admin.Close(context.Background()) }()

	if _, err := admin.Exec(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		t.Fatal(err)
	}
	tmpl, err := ensureTemplate(ctx, admin, adminURL)
	if err == nil {
		name := "pharmmes_t_" + randHex(6)
		_, err = admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", pgx.Identifier{name}.Sanitize(), pgx.Identifier{tmpl}.Sanitize()))
		if err == nil {
			_, _ = admin.Exec(ctx, "SELECT pg_advisory_unlock($1)", lockKey)
			return open(t, name, appURL, adminURL)
		}
	}
	_, _ = admin.Exec(ctx, "SELECT pg_advisory_unlock($1)", lockKey)
	t.Fatalf("testkit: 시험 DB 준비 실패: %v", err)
	return nil
}

func open(t testing.TB, name, appURL, adminURL string) *DB {
	t.Helper()
	db := &DB{Name: name, AppURL: withDB(appURL, name), AdminURL: withDB(adminURL, name)}
	pool, err := pgxpool.New(context.Background(), db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	db.Pool = pool
	t.Cleanup(func() {
		pool.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		conn, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			t.Logf("testkit: 정리 접속 실패(%s 남음): %v", name, err)
			return
		}
		defer func() { _ = conn.Close(ctx) }()
		if _, err := conn.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", pgx.Identifier{name}.Sanitize())); err != nil {
			t.Logf("testkit: %s 삭제 실패: %v", name, err)
		}
	})
	return db
}

// ensureTemplate은 현재 마이그레이션 내용에 맞는 템플릿 DB가 없으면 만든다. 호출자가 advisory lock을 잡고 있어야 한다.
func ensureTemplate(ctx context.Context, admin *pgx.Conn, adminURL string) (string, error) {
	dir, err := migrationsDir()
	if err != nil {
		return "", err
	}
	sum, err := hashDir(dir)
	if err != nil {
		return "", err
	}
	tmpl := "pharmmes_tmpl_" + sum[:12]

	var exists bool
	if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", tmpl).Scan(&exists); err != nil {
		return "", err
	}
	if exists {
		return tmpl, nil
	}
	// 이전 마이그레이션의 낡은 템플릿 정리(실패해도 무시)
	rows, err := admin.Query(ctx, "SELECT datname FROM pg_database WHERE datname LIKE 'pharmmes\\_tmpl\\_%'")
	if err == nil {
		olds, _ := pgx.CollectRows(rows, pgx.RowTo[string])
		for _, o := range olds {
			_, _ = admin.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", pgx.Identifier{o}.Sanitize()))
		}
	}
	building := tmpl + "_b"
	_, _ = admin.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", pgx.Identifier{building}.Sanitize()))
	if _, err := admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", pgx.Identifier{building}.Sanitize())); err != nil {
		return "", err
	}
	src, err := iofs.New(os.DirFS(dir), ".")
	if err != nil {
		return "", err
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5"+strings.TrimPrefix(withDB(adminURL, building), "postgres"))
	if err != nil {
		return "", fmt.Errorf("마이그레이션 준비: %w", err)
	}
	upErr := m.Up()
	srcErr, dbErr := m.Close()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		return "", fmt.Errorf("마이그레이션 실행: %w", upErr)
	}
	if err := errors.Join(srcErr, dbErr); err != nil {
		return "", err
	}
	// 완성된 뒤에만 정식 이름으로 — 중간에 죽어도 반쯤 만든 템플릿을 쓰지 않는다
	if _, err := admin.Exec(ctx, fmt.Sprintf("ALTER DATABASE %s RENAME TO %s", pgx.Identifier{building}.Sanitize(), pgx.Identifier{tmpl}.Sanitize())); err != nil {
		return "", err
	}
	return tmpl, nil
}

func withDB(raw, name string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Path = "/" + name
	return u.String()
}

func migrationsDir() (string, error) {
	root, err := moduleRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "db", "migrations"), nil
}

// moduleRoot는 현재 디렉터리에서 위로 go.mod를 찾는다.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("testkit: go.mod를 찾지 못함")
		}
		dir = parent
	}
}

// hashDir는 .sql 파일 이름과 내용(줄바꿈 정규화)의 SHA-256이다.
func hashDir(dir string) (string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".sql") {
			names = append(names, p)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		b, err := os.ReadFile(n)
		if err != nil {
			return "", err
		}
		h.Write([]byte(filepath.Base(n)))
		h.Write([]byte(strings.ReplaceAll(string(b), "\r\n", "\n")))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
