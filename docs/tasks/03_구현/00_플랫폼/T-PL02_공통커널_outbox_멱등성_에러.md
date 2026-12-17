# T-PL02 — 공통 커널: 시계 · ID · 에러 모델 · 멱등성 · outbox

| 항목 | 내용 |
|---|---|
| 도메인 | PL 플랫폼 (일반) |
| 주차 | W2 (1~2일차) |
| 브랜치 | `feat/T-PL02-shared-kernel` |
| 선행 | T-PL01 |
| 요구사항 | REQ-BT-006(멱등 기반), NFR-DI-001, NFR-DI-002 |
| 관련 시나리오 | 전체 (차단 응답 형식, 이벤트 전달) |

## 1. 목표
모든 컨텍스트가 같은 방식으로 **시간을 얻고, 에러를 내고, 중복 요청을 걸러내고, 이벤트를 원자적으로 발행**하게 하는 공통 부품.

## 2. 도메인 규칙
- INV-PL-1: 같은 `Idempotency-Key` + 같은 사용자 + 같은 요청 본문 → 같은 응답(처음 결과 재생). 본문이 다르면 `PL_IDEMPOTENCY_KEY_REUSED`(422).
- INV-PL-2: 이벤트는 업무 변경과 **같은 트랜잭션**에서 outbox에 쓰인다. 커밋 안 되면 이벤트도 없다.
- INV-PL-3: 구독자는 같은 이벤트를 두 번 받아도 결과가 같다 (`inbox_dedup`).
- INV-PL-4: 저장되는 모든 시각은 `Clock.Now()`(UTC). 

## 3. 시스템 설계
- `Clock` 인터페이스(`SystemClock`, `testkit.FakeClock`)
- `IDGen` (UUIDv7)
- `problem.Error{Code, Status, Title, Detail, BlockReasons []BlockReason}` — 도메인 에러를 HTTP로 바꾸는 매핑 테이블은 각 컨텍스트 `adapter/http`에서 등록
- `outbox.Publisher` — `Append(ctx, tx, Event)`; `outbox.Dispatcher` — 1초 폴링, `FOR UPDATE SKIP LOCKED`로 미발행 행을 가져와 구독자 호출 후 `published_at` 기록. 구독자 실패 시 재시도(지수 백오프), 5회 실패 시 `dead` 표시
- `idempotency.Middleware` — 상태 변경 메서드(POST/PUT/PATCH/DELETE)에서 키 필수

## 4. DB — `0002_pl_outbox_idempotency.up.sql`
```sql
platform.outbox(id uuid pk, aggregate_type text, aggregate_id uuid, event_type text,
  payload jsonb, occurred_at timestamptz, published_at timestamptz null,
  attempts int default 0, last_error text, dead bool default false)
  -- index (published_at) where published_at is null and not dead
platform.inbox_dedup(consumer text, event_id uuid, processed_at timestamptz, primary key(consumer, event_id))
platform.idempotency_key(key text, actor_id uuid, request_hash bytea, state text check (state in ('IN_PROGRESS','DONE')), status_code int,
  response jsonb, created_at timestamptz, primary key(key, actor_id))
-- D05 결정 4: 전달 완료 outbox·inbox_dedup 30일, idempotency_key 24시간 후 정리 작업으로 삭제
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/platform/clock/clock.go` | Clock, SystemClock |
| `internal/platform/ids/ids.go` | UUIDv7 생성 |
| `internal/platform/problem/problem.go` | 에러 타입, problem+json 직렬화, BlockReason |
| `internal/platform/outbox/{publisher,dispatcher,subscriber}.go` | 발행·전달·구독 등록 |
| `internal/platform/idempotency/{middleware,store}.go` | 키 확인·응답 저장 |
| `internal/testkit/{clock,assert}.go` | FakeClock, `AssertProblem(t, resp, code)` |

## 6. API
새 엔드포인트 없음. 공통 동작:
- 키 없이 상태 변경 → 400 `PL_IDEMPOTENCY_KEY_REQUIRED`
- 재요청 → 처음 응답 그대로 + 헤더 `Idempotent-Replayed: true`

## 7. 화면
- `web/src/shared/api/client.ts`: 상태 변경 요청에 자동으로 `Idempotency-Key`(crypto.randomUUID) 부착. **같은 버튼 재클릭/재시도는 같은 키 재사용**(요청 객체에 키 보관)
- `web/src/shared/api/problem.ts`: problem+json 파싱 → `ApiProblem` 타입
- `web/src/shared/ui/BlockedDialog.tsx`: `blockReasons`를 목록으로 보여 주는 공통 다이얼로그(코드·설명·대안)
- `web/src/shared/time.ts`: UTC → Asia/Seoul 표시 포맷

## 8. 시험
- `TestPL_Idempotency_ReplaysSameResponse`, `TestPL_Idempotency_RejectsDifferentBody`
- `TestPL_Outbox_RolledBackTxLeavesNoEvent`
- `TestPL_Dispatcher_DeliversOnce_WithConcurrentDispatchers` (디스패처 2개 동시 실행해도 구독자 결과 1회)
- `TestPL_Dispatcher_RetriesThenDeadLetters`
- 화면: BlockedDialog 렌더, 클라이언트 재시도 시 같은 키 사용
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestPL_NFRDI001_TimestampsFromServerClockUTC`, `TestPL_NFRDI002_EachRequestCommittedImmediately` + 검사 기록 `docs/test-report/inspection-clock.md`·`inspection-no-draft-batching.md`. 공통 도구 `testapp.NewApp`·`testapp.DispatchAll`(`internal/testkit/testapp`, `internal/bootstrap` 호출)도 이 작업에서 만든다

## 9. 완료 조건
- [ ] 위 시험 통과 + C01 공통 완료 정의
- [ ] `docs/design/`에 이벤트 봉투(envelope) 형식 기록: `{event_id, event_type, occurred_at, aggregate, payload, actor}`
- [ ] 디스패처 시작·종료가 `main.go`의 graceful shutdown과 연결

## 10. 하지 않는 것
감사 기록(T-AU01), SSE(T-HT01), 외부 메시지 브로커.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-PL02 공통 커널.
outbox 디스패처는 같은 프로세스에서 FOR UPDATE SKIP LOCKED 폴링으로 구현하고,
디스패처 2개가 동시에 돌아도 구독자가 이벤트를 한 번만 처리함을 시험으로 증명해라.
멱등성 키 저장과 업무 처리가 원자적이지 않으면 생기는 틈(처리 성공·키 저장 실패)을 어떻게 막을지 먼저 설명하고 내 승인을 받아라.
```
