# T-AU01 — 감사 원장 기초 (추가만 가능 · 같은 트랜잭션 · 차단 기록 · 해시 체인 컬럼)

| 항목 | 내용 |
|---|---|
| 도메인 | AU 감사 (일반, 공유 커널) |
| 주차 | W2 (2일차) — 기획서 7주차 항목 중 기초를 앞당김 |
| 브랜치 | `feat/T-AU01-audit-ledger` |
| 선행 | T-PL02 |
| 요구사항 | REQ-AU-001, REQ-AU-002, REQ-AU-004, REQ-AU-005, NFR-DI-003 |
| 관련 시나리오 | 전체, ⑦의 기반 |

## 1. 목표
이 작업 이후 모든 상태 변경 명령은 `AuditWriter`로 **누가·언제·무엇을·이전값·이후값·왜**를 같은 트랜잭션에서 남긴다. 차단된 시도도 남긴다.
**왜 앞당기나:** 7주차에 붙이면 2~6주차 모든 명령을 다시 고쳐야 한다. 해시 체인 컬럼도 지금 넣어 나중에 기존 행을 소급 계산하지 않게 한다.

## 2. 도메인 규칙
- INV-AU-1: 감사 행은 INSERT만. UPDATE/DELETE는 DB 트리거가 예외 발생.
- INV-AU-2: `occurred_at`은 서버 시각. `actor_id`는 인증된 사용자(시스템 작업은 `system` 고정 ID + 원인 이벤트 ID).
- INV-AU-3: `seq`는 빈틈 없이 증가(쓰기 직렬화로 보장), `hash = SHA-256(prev_hash || canonical_json(행 내용))`.
- INV-AU-4: 사유(reason)가 필요한 action(수정·예외·수기입력·취소)은 사유 없으면 명령 자체가 실패 — `AU_REASON_REQUIRED`.
- INV-AU-5: 차단은 업무 tx 롤백 후 **별도 tx**로 `<context>.<action>.BLOCKED` + `blockReasons`를 after에 기록.

## 3. 시스템 설계
- 공유 커널 포트 (모든 컨텍스트가 import 가능한 유일한 타 컨텍스트 패키지):
  ```go
  // internal/audit/contract/ports.go  (모든 컨텍스트가 import — contract 규칙의 대표 사례)
  type AuditWriter interface {
      Record(ctx context.Context, tx pgx.Tx, e Entry) error      // 업무와 같은 tx
      RecordBlocked(ctx context.Context, e Entry) error            // 별도 tx
  }
  ```
- 쓰기 직렬화: `SELECT last_seq, last_hash FROM audit.chain_head WHERE id = 1 FOR UPDATE` → 새 행 INSERT → `chain_head` 갱신 (ADR-004 확정 — advisory lock 대신 행 잠금)
- `canonical_json`: 키 정렬, 공백 없음, 시각 RFC3339Nano UTC — 검증기(T-AU02)가 같은 함수 사용
- 조회 API는 관리자·QA만

## 4. DB — `0003_au_audit_entry.up.sql`
```sql
audit.audit_entry(seq bigint primary key, occurred_at timestamptz not null,
  actor_id uuid not null, actor_role text, context text not null, action text not null,
  entity_type text not null, entity_id text not null,
  batch_id uuid null,   -- 배치에 속한 행동이면 기록 (T-RV01이 배치별 BLOCKED 수집에 사용)
  before jsonb, after jsonb, reason text, request_id text, cause_event_id uuid null,  -- D05
  prev_hash bytea not null, hash bytea not null)
-- index (entity_type, entity_id, seq), index (occurred_at), index (action), index (batch_id, seq)
-- trigger: BEFORE UPDATE OR DELETE → RAISE EXCEPTION 'audit is append-only'
-- genesis 행: seq=0, prev_hash = 32바이트 0
audit.chain_head(id smallint pk check (id = 1), last_seq bigint, last_hash bytea)  -- D05: FOR UPDATE로 seq·해시 직렬화
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/audit/domain/entry.go` | Entry 값 객체, action 이름 규칙 검증(`ctx.entity.verb`) |
| `internal/audit/domain/hash.go` | canonical_json, 해시 계산 (순수 함수) |
| `internal/audit/contract/ports.go` | AuditWriter, AuditQuery (제공 포트) |
| `internal/audit/adapter/pg/writer.go` | 직렬화 잠금 + INSERT |
| `internal/audit/adapter/http/handlers.go` | 조회 API |
| `internal/platform/httpx/blocked.go` | 도메인 차단 에러 → RecordBlocked 호출 공통 처리 |
| `internal/testkit/audit.go` | `AssertAudit`, `AssertBlocked` |

## 6. API
| 메서드 | 경로 | 역할 | 성공 |
|---|---|---|---|
| GET | `/api/v1/audit/entries?entityType=&entityId=&action=&from=&to=&cursor=` | QA, 관리자 | 200 목록 |
| GET | `/api/v1/audit/entities/{type}/{id}/trail` | QA, 관리자 | 200 해당 엔티티 이력(시간순) |

## 7. 화면
- `web/src/domains/audit/pages/AuditTrailPage.tsx` (`/qa/audit`): 필터(엔티티·행동·기간·사용자), 표(시각·사용자·역할·행동·이전→이후 diff·사유)
- `web/src/domains/audit/components/AuditDiff.tsx`: before/after JSON 차이 강조
- `EntityTrailDrawer` 공통 부품: 이후 모든 상세 화면에서 "이력 보기" 버튼으로 재사용

## 8. 시험
- 단위: `TestAU_Hash_IsDeterministic`, `TestAU_CanonicalJSON_KeyOrderIndependent`
- 통합: `TestAU_REQ001_RecordInSameTx_RollbackLeavesNothing`, `TestAU_REQ002_UpdateRejectedByTrigger`, `TestAU_REQ004_BlockedRecordedAfterRollback`
- 동시성: `TestAU_ConcurrentWrites_SeqGapless_ChainValid` (goroutine 200개)
- 화면: diff 렌더, 필터 쿼리 생성
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestAU_REQ005_EntityHistory_ChronologicalWithActors`. 감사 동시 쓰기 200: seq 빈틈 0·체인 통과 필수, 처리량 ≥ 500건/초(미달 시 ADR-004 재검토)

## 9. 완료 조건
- [ ] 위 시험 통과
- [ ] `docs/design/audit-actions.md`에 action 이름 규칙과 사유 필수 action 목록
- [ ] 200개 동시 쓰기 시 초당 처리량 측정값 기록 (ADR-004 결과 칸)

## 10. 하지 않는 것
위조 검증기·DB 권한 강화·체크포인트(T-AU02), 서명(T-SG01).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-AU01 감사 원장 기초.
AuditWriter는 업무와 같은 pgx.Tx를 받아 쓰고, 해시 체인은 advisory lock으로 직렬화해라.
canonical_json은 검증기에서도 재사용하므로 domain 패키지의 순수 함수로 만들어라.
도메인 차단 에러가 HTTP 계층에서 자동으로 RecordBlocked 되도록 공통 처리기를 만들되,
각 컨텍스트 핸들러가 이를 빠뜨리면 시험에서 잡히는 구조를 제안해라.
```
