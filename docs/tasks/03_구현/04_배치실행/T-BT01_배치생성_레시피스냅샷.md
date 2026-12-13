# T-BT01 — 배치 생성 · 레시피 버전 고정(스냅샷) · 작업지시 발행

| 항목 | 내용 |
|---|---|
| 도메인 | BT 배치실행 (핵심) |
| 주차 | W3 (1일차) |
| 브랜치 | `feat/T-BT01-batch-creation` |
| 선행 | T-RC02 |
| 요구사항 | REQ-BT-001, REQ-BT-002 |
| 관련 시나리오 | 전체의 시작점 |

## 1. 목표
관리자가 제품과 계획 수량을 고르면 **유효 레시피 버전이 스냅샷으로 복사된** 배치가 생기고, 단계 행이 펼쳐지며, 작업지시를 발행하면 현장 작업자 목록에 나타난다.

## 2. 도메인 규칙
- INV-BT-1: 배치는 생성 시점의 EFFECTIVE 레시피 버전을 `recipe_snapshot`으로 고정. 이후 레시피 변경 영향 없음.
- INV-BT-2: 배치 번호 `<제품코드>-<YY>-<4자리 순번>` 제품·연도별 빈틈 없이 증가, 중복 불가.
- INV-BT-3: 단계는 스냅샷의 단계 순서대로 `seq` 1..n 생성, 첫 단계만 READY(작업지시 발행 시), 나머지 PENDING.
- INV-BT-4: CREATED에서만 취소 가능(사유 필수). 작업지시 발행 후 취소 불가(MVP).
- INV-BT-5: 계획 수량 > 0, 원료 지시량은 계획 수량 비례로 스케일(스냅샷 기준량 대비) — 결과를 스냅샷에 저장.

## 3. 시스템 설계
- 애그리거트: `Batch`(루트) ⊃ `Step`들 — 순서 불변식이 배치 전체에 걸치므로 한 애그리거트 (D03 결정 확인)
- 사용 포트: `recipe.RecipeCatalog.GetEffectiveVersion`
- 발행 이벤트: `BatchCreated`(DP가 칭량 지시 생성, GN·RV 구독), `BatchReleasedToFloor`
- **배치 이벤트 로그**: 모든 Batch 상태 변경은 `batch.batch_event`에도 같은 tx로 기록 (T-BT04 복구 검증의 재료 — 지금부터 쌓아야 함)
- 감사 action: `batch.batch.created|released_to_floor|cancelled`

## 4. DB — `0008_bt_batch.up.sql`
```sql
batch.batch(id, batch_no unique, product_code, recipe_version_id, recipe_snapshot jsonb,
  planned_qty numeric, uom, state check(...), hold_state check (hold_state in ('NONE','ON_HOLD')) default 'NONE',
  version, created_at, created_by, released_at, released_by)
batch.step(id, batch_id references batch.batch, seq, step_code, unit_procedure, name,
  state check (state in ('PENDING','READY','IN_PROGRESS','COMPLETED')),
  requires_verification bool, equipment_id uuid null, started_at, started_by, completed_at, completed_by,
  version, unique(batch_id, seq), unique(batch_id, step_code))
batch.batch_no_counter(product_code, year, last_no, primary key(product_code, year))
batch.batch_event(seq bigserial pk, batch_id, event_type, payload jsonb, occurred_at)
```
채번: `INSERT ... ON CONFLICT DO UPDATE SET last_no = last_no + 1 RETURNING last_no` (같은 tx)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/batch/domain/{batch,step,batchno,events,errors}.go` | 생성·취소·발행 규칙 |
| `internal/batch/domain/scaling.go` | 원료 지시량 스케일 (순수 함수, 반올림 규칙 주석) |
| `internal/batch/app/{create,release,cancel,queries,ports}.go` | |
| `internal/batch/adapter/pg/{batch_repo,event_log}.go` | 애그리거트 저장 + batch_event 기록 |
| `internal/batch/adapter/http/*.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/batch/batches` {productCode, plannedQty} | ADMIN | 201 {id, batchNo} | `BT_NO_EFFECTIVE_RECIPE`, `BT_INVALID_QTY` |
| POST | `/api/v1/batch/batches/{id}/release-to-floor` | ADMIN | 200 | `BT_INVALID_STATE` |
| POST | `/api/v1/batch/batches/{id}/cancel` {reason} | ADMIN | 200 | `BT_INVALID_STATE` |
| GET | `/api/v1/batch/batches?state=&product=` | 로그인 | 200 | |
| GET | `/api/v1/batch/batches/{id}` | 로그인 | 200 배치+단계+스냅샷 요약 | |

## 7. 화면
- `/admin/batches/new`: 제품 선택 → 유효 레시피 버전 표시(버전·승인자) → 계획 수량 → 스케일된 원료 지시량 미리보기 → 생성
- `/admin/batches`: 목록(상태·보류 배지), 작업지시 발행 버튼
- `/op/batches`: 작업자용 — 발행된 배치만, 큰 카드형 목록
- `/op/batches/{id}`: 배치 실행 화면 골격 — 단계 타임라인(상태별 색), 단계 상세 영역은 T-BT02에서

## 8. 시험
- 단위: 채번 형식, 스케일 반올림, 상태 전이
- 통합: `TestBT_REQ001_SnapshotUnaffectedByLaterRecipeChange`, `TestBT_REQ002_ConcurrentCreate_UniqueBatchNo`(100개 동시), `TestBT_Create_WritesBatchEventAndOutbox`
- 화면: 생성 폼, 타임라인 렌더

## 9. 완료 조건
- [ ] 생성 1건 = batch 1 + step n + batch_event 1 + outbox 1 + audit 1 (한 tx)
- [ ] 100개 동시 생성 시 번호 빈틈·중복 0
- [ ] 시드에 데모용 배치 2개(PRD-A, PRD-B) 생성·발행

## 10. 하지 않는 것
단계 착수·완료(T-BT02), 칭량 지시 생성(T-DP01이 BatchCreated 구독으로 구현).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-BT01 배치 생성.
Batch 애그리거트가 Step을 품는 구조로 만들고, 저장 시 batch·step·batch_event·outbox·audit를 한 tx로 기록해라.
레시피 컨텍스트는 RecipeCatalog 포트로만 접근하고, recipe 패키지의 domain을 import하지 마라.
batch_event는 T-BT04에서 상태 재생에 쓰이므로, 재생에 충분한 정보(이전/이후 상태)를 payload에 넣어라.
```
