# T-BT02 — 단계 착수 · 완료 · 순서 강제 · 선행조건 게이트 틀

| 항목 | 내용 |
|---|---|
| 도메인 | BT 배치실행 (핵심) |
| 주차 | W3 (2~3일차) |
| 브랜치 | `feat/T-BT02-step-sequence` |
| 선행 | T-BT01 |
| 요구사항 | REQ-BT-003, REQ-BT-004, REQ-BT-007, REQ-BT-009, REQ-BT-010, REQ-BT-012 |
| 관련 시나리오 | ④ 단계 건너뛰기 (+ ②③⑤의 게이트 틀) |

## 1. 목표
작업자가 READY 단계만 착수·완료할 수 있고, 순서를 건너뛰면 차단·사유 기록된다. 착수 선행조건은 **게이트(포트) 목록**으로 조립되어, 이후 EQ·HT·DP 작업이 게이트 구현만 끼워 넣으면 된다.

## 2. 도메인 규칙
- INV-BT-6: 착수는 `READY` 단계만. 직전 단계 미완료 → `BT_SEQUENCE_VIOLATION`.
- INV-BT-7: 배치 `hold_state = ON_HOLD` → 착수·완료 모두 `BT_BATCH_ON_HOLD`.
- INV-BT-8: 완료는 `IN_PROGRESS`이고 착수자 또는 같은 역할 작업자, 필수 기록 입력 완료(단위 공정별 `params` 실측값), 수행 서명(PERFORMED).
- INV-BT-9: 단계 완료 → 다음 단계 READY (같은 tx). 마지막 단계 완료 → 배치 COMPLETED.
- INV-BT-10: 공정 파라미터 실측값이 레시피 범위를 벗어나면 완료는 되되 **ProcessParameterExcursion** 이벤트 발행(일탈 후보, T-DV01이 구독).
- INV-BT-11: 게이트는 모두 평가하고 **실패 사유를 전부** 반환(첫 실패에서 멈추지 않음 — 작업자가 한 번에 다 보도록).

## 3. 시스템 설계
```go
// internal/batch/app/ports.go
type StartGate interface {
    Name() string
    Check(ctx context.Context, q GateQuery) ([]BlockReason, error) // 빈 슬라이스 = 통과
}
type GateQuery struct { BatchID, StepID uuid.UUID; StepCode, UnitProcedure string; EquipmentID *uuid.UUID; At time.Time }
```
- 이 작업에서 등록하는 게이트: `SequenceGate`, `HoldGate(배치 보류)` (도메인 내부)
- 외부 게이트 자리(이 작업에서는 항상 통과하는 `NoopGate`로 등록, 이후 교체):
  `EquipmentReadinessGate`(T-EQ02), `HoldTimeGate`(T-HT01), `DispenseCompleteGate`(T-DP01, 칭량 단계 완료 조건)
- 착수 시 설비 지정: 요청에 `equipmentId` (단위 공정의 `equipment_class`와 일치해야 함 — 일치 검사는 T-EQ02)
- 발행 이벤트: `StepStarted`, `StepCompleted`, `BatchCompleted`, `ProcessParameterExcursion`
- 감사 action: `batch.step.started|completed`, `batch.step.start.BLOCKED`, `batch.batch.completed`

## 4. DB — `0009_bt_step_execution.up.sql`
```sql
batch.step_record(id, step_id references batch.step, param_code, value numeric, uom,
  in_range bool, recorded_by, recorded_at)
-- step에 performed_sig_id uuid 추가
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/batch/domain/step_lifecycle.go` | D04 Step 상태 표 |
| `internal/batch/domain/gates.go` | SequenceGate, BatchHoldGate (순수) |
| `internal/batch/app/start_step.go` | 게이트 조립·평가 → 도메인 Start |
| `internal/batch/app/complete_step.go` | 기록 검증 → 서명 → Complete → 다음 단계 READY |
| `internal/batch/app/record_params.go` | 공정 파라미터 실측값 입력 |
| `internal/batch/adapter/gates/noop.go` | 임시 게이트 (교체 시 삭제) |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/batch/batches/{id}/steps/{stepId}/start` {equipmentId?} | OPERATOR | 200 | 409 `BT_SEQUENCE_VIOLATION`, `BT_BATCH_ON_HOLD`, `BT_INVALID_STEP_STATE` (+ 게이트별 코드, `blockReasons[]`) |
| PUT | `/api/v1/batch/batches/{id}/steps/{stepId}/records` | OPERATOR | 200 | `BT_INVALID_STEP_STATE` |
| POST | `/api/v1/batch/batches/{id}/steps/{stepId}/complete` {signature} | OPERATOR | 200 | `BT_RECORDS_INCOMPLETE`, `SG_REAUTH_FAILED` |

## 7. 화면 (`/op/batches/{id}`)
- 단계 타임라인: PENDING(회색) · READY(파랑, 착수 버튼) · IN_PROGRESS(진행) · COMPLETED(체크)
- 단계 상세: 레시피 지시(공정 조건·주의사항) / 설비 선택(바코드 스캔 필드) / 실측값 입력 폼(범위 밖이면 주황 경고 + "일탈 후보" 문구) / [완료] → SignatureModal(PERFORMED)
- 차단 시 공통 `BlockedDialog`에 사유 전부 표시
- PENDING 단계 착수 버튼은 숨기지 않고 비활성 + "이전 단계 미완료" 툴팁 (그래도 API로 시도하면 서버가 막음 — 시나리오 ④)

## 8. 시험
- 단위: 상태 표, `SequenceGate` 경계, 게이트 실패 사유 누적
- 통합/API: `TestBT_REQ003_StartOutOfSequence_Blocked_Audited`(시나리오 ④), `TestBT_REQ007_OnHoldBlocksStartAndComplete`, `TestBT_CompleteLastStep_BatchCompleted`, `TestBT_REQ010_ParamOutOfRange_EmitsExcursionEvent`
- 시나리오: `tests/scenarios/s04_skip_step_test.go`
- 화면: 비활성 버튼, BlockedDialog 다중 사유
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestBT_REQ004_StartGates_AllReasonsReturnedInOrder`, `TestBT_REQ009_StepRecordsServerTimeActorEquipment`, `TestBT_REQ012_YieldRecordedWithTheoretical`

## 9. 완료 조건
- [ ] 시나리오 ④ 통과: 상태 불변 + 409 + 감사 BLOCKED
- [ ] 게이트 등록이 `module.go` 한 곳에서 보이고, Noop 게이트에 `TODO(T-EQ02|T-HT01|T-DP01)` 주석
- [ ] PRD-A 시드 배치를 API로 처음부터 끝까지 완료 가능(외부 게이트 Noop 상태)

## 10. 하지 않는 것
멱등성·동시성 1,000회(T-BT03), 확인자 2인 서명(T-SG02), 보류 걸기·해제(T-DV01).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-BT02 단계 착수·완료·순서 강제.
착수 선행조건을 StartGate 인터페이스 목록으로 설계하고, 모든 게이트를 평가해 실패 사유를 전부 모아 반환해라.
외부 컨텍스트 게이트는 지금은 NoopGate로 등록하되 교체 지점을 module.go 한 곳에 모아라.
시나리오 ④를 tests/scenarios에 먼저 작성해 실패를 확인한 뒤 구현해라.
```
