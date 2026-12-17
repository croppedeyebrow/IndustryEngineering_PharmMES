// 목적: 트랜잭션 경계 헬퍼 — 모든 명령 서비스가 업무 변경·감사·outbox를 한 트랜잭션에 묶을 때 쓴다.
// 기능: WithTx(ctx, beginner, fn): fn이 nil이면 커밋, 에러면 롤백 후 원래 에러, 패닉이면 롤백 후 다시 패닉.
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/db/tx_test.go, docs/design/05-domain-model.md §6
package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Beginner는 트랜잭션을 시작할 수 있는 것(*pgxpool.Pool, *pgx.Conn)이다.
type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// WithTx는 fn을 트랜잭션 안에서 실행한다.
func WithTx(ctx context.Context, b Beginner, fn func(tx pgx.Tx) error) (err error) {
	tx, err := b.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: 트랜잭션 시작 실패: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(context.WithoutCancel(ctx)); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return errors.Join(err, fmt.Errorf("db: 롤백 실패: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: 커밋 실패: %w", err)
	}
	return nil
}
