// 목적: PostgreSQL 접근 기반 — pgx 풀 생성과 트랜잭션 헬퍼.
// 기능: NewPool(풀 설정), WithTx(커밋·롤백·패닉 시 롤백). ORM 없이 pgx 직접 SQL(ADR-002).
// 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: internal/platform/db/pool.go, internal/platform/db/tx.go
package db
