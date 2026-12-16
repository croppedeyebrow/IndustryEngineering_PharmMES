# ADR-002: 언어·DB 접근 — Go + pgx 직접 SQL

상태: 채택
날짜: 2026-12-16
연관: C03 §4, `docs/design/08-erd.md`, T-PL01·T-PL02·T-BT03, CLAUDE.md(ORM 금지)

## 맥락
- 동시성 제어가 핵심 요구사항이다: 조건부 갱신(INV-BT-12), 부분 unique(INV-RC-9, T-BT03), 설비 예약 조건부 UPDATE(INV-EQ-12) — REQ-BT-005, REQ-BT-006.
- 감사·규제 대응에서 "어떤 SQL이 무엇을 바꾸는가"를 코드에서 바로 보여 줄 수 있어야 한다(REQ-AU-001, NFR-DI-003).
- 성능 목표: 단계 착수 p95 < 200ms, 동시 50 (NFR-PERF-001).
- 학습 목표: Go 백엔드와 PostgreSQL을 직접 다루는 경험.

## 선택지
| 선택지 | 장점 | 단점 |
|---|---|---|
| A. Go + pgx 직접 SQL | SQL이 코드에 그대로 보임(`WHERE state='READY' AND version=$2`). 트랜잭션·잠금·`FOR UPDATE`·`ON CONFLICT`를 명시적으로 제어. 의존성 최소 | 행 스캔 코드가 반복됨. 컴파일 시 SQL 검증 없음 → 통합 시험(실제 DB)으로 보완 |
| B. Go + sqlc (SQL → 타입 안전 코드 생성) | SQL 가시성 유지 + 타입 안전 | 게이트·검토 화면처럼 조건이 바뀌는 동적 조회에 약함. 생성 단계·도구가 추가 |
| C. Go + GORM (ORM) | CRUD가 빠름 | 실행 SQL이 숨겨짐, 조건부 갱신·잠금 의도가 흐려짐. 프로젝트 규칙 위반 |

## 결정
**Go + `pgx/v5`로 직접 SQL을 쓴다.** 함께 확정: 마이그레이션 `golang-migrate`(단일 순번 `db/migrations/NNNN_<ctx>_*.sql`), 기본키 UUID v7을 앱에서 생성, HTTP 라우터 `chi`, 시각은 `Clock.Now()`.

## 결과
- 좋아지는 것: 동시성 방어선(조건부 UPDATE·unique)이 코드 리뷰에서 그대로 보인다. archtest R8이 SQL 문자열의 스키마 참조를 검사할 수 있다.
- 감수하는 것: 스캔 보일러플레이트. SQL 오타는 통합 시험에서야 드러남 → 어댑터마다 `testkit.NewDB` 통합 시험 필수(C03 시험 표).
- 다시 볼 조건: 단순 조회 쿼리가 크게 늘어 스캔 코드가 유지보수 부담이 되면 그 부분만 sqlc 도입 검토.
- **잠금 전략 실측(T-BT03이 채움)**: 낙관적(version) vs 로드 시 `FOR UPDATE` — 1,000 경쟁에서 성공률·p95·재시도 수를 여기에 추가한다.
