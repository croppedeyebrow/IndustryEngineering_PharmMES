// 목적: pgx 연결 풀 생성.
// 기능: 접속 문자열을 해석해 풀 크기·유휴 시간 기본값을 넣고 풀을 만든다. 연결은 처음 쓸 때 맺는다(지연 연결) — 확인은 /readyz의 Ping.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: cmd/mes-api/main.go, internal/platform/httpx/health.go
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool은 url(postgres://…)로 풀을 만든다. url의 pool_max_conns 등 쿼리 설정이 있으면 그것이 우선한다.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("db: 접속 문자열 해석 실패: %w", err)
	}
	if cfg.MaxConnIdleTime == 0 {
		cfg.MaxConnIdleTime = 5 * time.Minute
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: 풀 생성 실패: %w", err)
	}
	return pool, nil
}
