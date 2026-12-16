# T-EQ02 — 단계 착수 설비 게이트 · 사용 상태 자동 전이 · 포장 라인 클리어런스

| 항목 | 내용 |
|---|---|
| 도메인 | EQ 설비청소 (지원) ↔ BT 연결 |
| 주차 | W5 (1~2일차) |
| 브랜치 | `feat/T-EQ02-equipment-gate` |
| 선행 | T-EQ01, T-BT02 |
| 요구사항 | REQ-EQ-002, REQ-EQ-003, REQ-BT-004, REQ-EQ-004 |
| 관련 시나리오 | **⑤ 청소 유효기간이 지난 설비** |

## 1. 목표
단계 착수 시 지정 설비(와 소속 실)가 사용 가능하지 않으면 차단하고, 착수·완료에 따라 설비 상태가 IN_USE·DIRTY로 자동 전이된다. 포장 단계는 라인 클리어런스(2인)가 있어야 착수된다.

## 2. 도메인 규칙
- INV-EQ-7: 착수 요청의 설비 class = 레시피 단계의 `equipment_class` — 아니면 `EQ_WRONG_EQUIPMENT_CLASS`.
- INV-EQ-8: `EquipmentReadiness.Check` 사유가 있으면 착수 차단 (`EQ_CLEAN_EXPIRED` 등).
- INV-EQ-9: 한 설비는 동시에 한 배치 단계만 IN_USE — `EQ_IN_USE_BY_OTHER_BATCH`.
- INV-EQ-10: 설비 `IN_USE`(배치·단계 ID 기록)는 착수 tx의 예약(INV-EQ-12)으로 전이. `StepCompleted` → `DIRTY`(dirty_since=완료 시각) + 예약 해제. 이벤트 처리 멱등.
- INV-EQ-12 (D03): `EquipmentReservation.Reserve(ctx, tx, equipmentID, batchID, stepID)`는 **호출자(BT 착수) tx**에서 조건부 UPDATE(`… WHERE id=$1 AND cleaning_status='CLEAN' AND in_use_step_id IS NULL`) — 0행이면 사유 반환, 착수 tx 전체 롤백.
- INV-EQ-11: 포장 단위 공정 착수 전, 해당 실·배치의 라인 클리어런스 기록(체크리스트 전 항목 확인 + 수행자·확인자 서명) 필요 — `EQ_LINE_CLEARANCE_MISSING`. 클리어런스는 직전 포장 배치 이후의 것이어야 함.

## 3. 시스템 설계
- **경쟁 조건 주의**: 게이트 조회(EQ)와 착수(BT)가 다른 트랜잭션이면 두 배치가 같은 설비를 동시에 잡을 수 있다. 해결안(ADR 또는 D03 결정):
  - A. EQ에 `ReserveForStep(equipmentID, batchID, stepID)` 명령 — BT 착수 tx 안에서 같은 DB tx로 호출(모듈형 모놀리스라 가능, 단 경계 위반 소지) 
  - B. `equipment.equipment`에 `in_use_by_step uuid` + 조건부 UPDATE를 EQ 포트가 **호출자 tx를 받아** 수행(포트 시그니처에 tx 전달 — AU·SG와 같은 패턴)
  - 권장: **B** (같은 tx, 포트 경유, 경계 유지). → **D03 확정: B** (`docs/design/04-context-map.md` §6 결정 2, `05-domain-model.md` §5). ADR-008로 기록.
- `EquipmentReadinessGate`(BT 착수 게이트) 교체 + `LineClearanceGate`(포장 단계만)
- 감사 action: `equipment.reserved|released|status.dirty`, `equipment.line_clearance.recorded`

## 4. DB — `0014_eq_gate_clearance.up.sql`
- `equipment.equipment`: `in_use_batch_id uuid null, in_use_step_id uuid null`
- `equipment.line_clearance`(D05) + 체크리스트 템플릿 `equipment.clearance_template(room_class, items jsonb)`
  예 항목: 이전 제품·자재 제거, 이전 인쇄물·라벨 제거, 설비 표면 청결, 폐기물 비움, 라인 표시판 교체

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/equipment/app/reserve.go` | tx 받는 예약 (해제는 `StepCompleted` 처리) |
| `internal/equipment/adapter/events/step_handlers.go` | StepCompleted 구독 |
| `internal/equipment/app/line_clearance.go` | 기록·조회 |
| `internal/batch/adapter/gates/equipment_gate.go` | Noop 교체 |
| `internal/batch/adapter/gates/line_clearance_gate.go` | 포장 단계 전용 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/equipment/rooms/{id}/line-clearances` {batchId, items[], performedSig, verifiedSig} | OPERATOR+VERIFIER | 201 | `EQ_CHECKLIST_INCOMPLETE`, `EQ_SAME_PERSON_VERIFY` |
| (기존) POST | `/api/v1/batch/.../start` | | | + `EQ_CLEAN_EXPIRED`, `EQ_NOT_CLEAN`, `EQ_WRONG_EQUIPMENT_CLASS`, `EQ_IN_USE_BY_OTHER_BATCH`, `EQ_LINE_CLEARANCE_MISSING` |

## 7. 화면
- 배치 실행 화면 단계 상세: 설비 스캔 즉시 readiness 미리 확인(초록/빨강 + 사유) — 착수 시 서버가 다시 확인
- 차단 시 BlockedDialog에 "청소 기록 화면으로 이동" 대안 버튼
- `/op/rooms/{id}/line-clearance`: 체크리스트(항목별 체크), 수행·확인 2인 서명

## 8. 시험
- 통합: `TestEQ_REQ002_ExpiredEquipment_BlocksStart`, `TestEQ_WrongClass_Blocked`, `TestEQ_TwoBatchesSameEquipment_OneWins`(동시), `TestEQ_StepEvents_TransitionInUseDirty_Idempotent`, `TestEQ_REQ003_PackagingWithoutClearance_Blocked`
- 시나리오: `tests/scenarios/s05_expired_equipment_test.go` — 차단 → 청소 기록 → 착수 성공
- 화면: 스캔 미리 확인, 체크리스트 미완료 시 서명 버튼 비활성
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestEQ_REQ004_DirtyHoldExceeded_FlaggedOnceAndEmitted`

## 9. 완료 조건
- [ ] 시나리오 ⑤ 통과
- [ ] 설비 이중 사용 동시성 시험 통과
- [ ] 경쟁 조건 해결 방식 결정 기록(ADR 또는 D03 갱신)

## 10. 하지 않는 것
설비 정비·교정 관리, 실 차압·온습도 모니터링.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-EQ02 설비 착수 게이트·라인 클리어런스.
§3의 경쟁 조건 해결안 A/B를 코드 수준 예시와 함께 비교하고 내 결정을 받은 뒤 구현해라.
시나리오 ⑤ 시험을 먼저 작성하고, 두 배치가 같은 설비로 동시에 착수하는 경쟁 시험을 포함해라.
```
