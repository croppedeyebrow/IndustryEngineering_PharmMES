# T-DP01 — 칭량: LOT 스캔 적합성 · 허용 오차 · 저울 값 기록(모의) · 원료 소비

| 항목 | 내용 |
|---|---|
| 도메인 | DP 칭량 (핵심) |
| 주차 | W4 (3~5일차) |
| 브랜치 | `feat/T-DP01-dispensing` |
| 선행 | T-BT02, T-MT01, T-EQ01 |
| 요구사항 | REQ-DP-001, REQ-DP-002, REQ-DP-003, REQ-DP-004, REQ-DP-005 |
| 관련 시나리오 | **① 재시험일이 지난 부형제** |

## 1. 목표
칭량 단계에서 작업자가 원료 LOT 바코드를 찍는 순간 적합성이 판정되고, 저울 값이 자동 기록되며, 허용 오차 안에서만 확정된다. 모든 원료 칭량이 끝나야 칭량 단계를 완료할 수 있다.

## 2. 도메인 규칙
- INV-DP-1: 배치 생성(`BatchCreated`) 시 스냅샷의 원료 지시마다 `DispenseOrder`(state `OPEN`) 생성 — 멱등.
- INV-DP-2: LOT 스캔 → `LotEligibility.Check` 실패 시 기록 없이 차단 `DP_LOT_NOT_ELIGIBLE` + 사유 + **대체 LOT 후보(FEFO 3개)**. 차단은 감사 `dispensing.scan.BLOCKED`.
- INV-DP-3: 저울 `CheckScale` 실패 → `DP_SCALE_NOT_READY`.
- INV-DP-4: `net = gross - tare`, `|net - target| / target ≤ tolerance` 일 때만 확정. 밖이면 `DP_OUT_OF_TOLERANCE`(확정 불가, 재칭량).
- INV-DP-5: 값 출처 `SCALE`(자동) 기본. `MANUAL`은 사유 필수 + 확인자 VERIFIED 서명(검토 예외 항목이 됨).
- INV-DP-6: 한 지시에 여러 LOT 분할 칭량 허용 — 합계가 허용 오차 안이면 지시 `COMPLETED`.
- INV-DP-7: 확정 시 `MaterialConsumed`(MT 수량 차감, GN 계보) 발행, 모든 지시 완료 시 `DispenseCompleted`(배치·단계별).
- INV-DP-8: 칭량 단계 완료 게이트: 해당 단계의 모든 지시 `COMPLETED` — 아니면 `DP_DISPENSE_INCOMPLETE`.

## 3. 시스템 설계
- 애그리거트: `DispenseOrder` ⊃ `DispenseRecord`
- 사용 포트: `material.LotEligibility`, `equipment.EquipmentReadiness.CheckScale`, `signature.SignatureService`
- BT에 제공: `DispenseStatus.IsComplete(batchID, stepID)` → T-BT02의 `NoopGate`를 **완료 게이트**로 교체 (칭량 단위 공정 단계의 Complete에 적용 — 착수 게이트 아님에 유의, BT에 `CompleteGate` 개념 추가)
- 저울 모의: `internal/dispensing/adapter/scale/sim.go` — `GET /api/v1/dispensing/scales/{id}/reading` 이 현재 무게(시뮬레이션: 목표값 근처 노이즈, 데모용 조작 API 포함). 실제 저울 드라이버 인터페이스 `ScaleReader`로 추상화
- 감사 action: `dispensing.order.created`, `dispensing.scan.accepted|BLOCKED`, `dispensing.record.confirmed|BLOCKED`, `dispensing.order.completed`

## 4. DB — `0013_dp_dispensing.up.sql`
D05의 `dispensing.dispense_order`(unique(batch_id, material_code, step_id)), `dispense_record`(`source check in ('SCALE','MANUAL')`, `manual_reason`, `verified_sig_id`)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/dispensing/domain/{order,record,tolerance}.go` | 허용 오차·분할 칭량 합계 |
| `internal/dispensing/app/{on_batch_created,scan_lot,confirm_weighing,queries,ports}.go` | |
| `internal/dispensing/adapter/scale/{reader,sim}.go` | 저울 추상화·시뮬레이터 |
| `internal/batch/app/ports.go` (수정) | `CompleteGate` 인터페이스 추가 |
| `internal/batch/adapter/gates/` | `DispenseCompleteGate` 연결, Noop 삭제 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/dispensing/batches/{batchId}/orders` | OPERATOR | 200 지시 목록·진행률 | |
| POST | `/api/v1/dispensing/orders/{id}/scan` {lotNo, scaleId} | OPERATOR | 200 {accepted, lot} | 409 `DP_LOT_NOT_ELIGIBLE`(+`alternatives[]`), `DP_SCALE_NOT_READY` |
| POST | `/api/v1/dispensing/orders/{id}/records` {lotId, scaleId, tare, source, manual?} | OPERATOR | 201 | `DP_OUT_OF_TOLERANCE`, `AU_REASON_REQUIRED` |
| GET | `/api/v1/dispensing/scales/{id}/reading` | OPERATOR | 200 {gross, stable} | |

## 7. 화면 (`/op/batches/{id}/dispense`) — 시나리오 ①의 무대
1. 지시 목록(원료·지시량·허용범위·진행률)
2. 지시 선택 → 저울 선택(바코드) → **LOT 바코드 스캔 필드**(Enter)
3. 부적합 → 빨간 전체 화면 경고: "재시험일 경과 (2026-11-30)" + 대체 LOT 후보 카드 3개
4. 적합 → 큰 무게 표시(실시간 폴링 500ms), 허용 범위 막대(초록 구간), 범위 안 + 안정 시에만 [확정] 활성
5. 수기 입력 토글 → 사유 + 확인자 서명

## 8. 시험
- 단위: 허용 오차 경계(정확히 경계값 포함), 분할 칭량 합계
- 통합: `TestDP_REQ001_ExpiredRetestLot_Blocked_WithAlternatives`, `TestDP_REQ002_OutOfTolerance_CannotConfirm`, `TestDP_REQ003_Manual_RequiresReasonAndVerifier`, `TestDP_REQ004_UncheckedScale_Blocked`, `TestDP_OnBatchCreated_Idempotent`, `TestDP_DispenseIncomplete_BlocksStepComplete`
- 시나리오: `tests/scenarios/s01_expired_excipient_test.go` — 통과 기준은 C05 ①
- 화면: 부적합 경고 + 대체 LOT 표시, 확정 버튼 활성 조건
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestDP_REQ005_ConfirmCreatesLabelData`

## 9. 완료 조건
- [ ] 시나리오 ① 통과 (칭량 기록 0건, 사유 `RETEST_DATE_PASSED`, 대체 후보, 감사 BLOCKED 1건)
- [ ] 확정 1건 → MT 수량 차감(이벤트 경유) 확인
- [ ] BT 완료 게이트 교체, Noop 제거

## 10. 하지 않는 것
실제 저울 통신(RS-232 등), 칭량 라벨 인쇄, 계보 기록(T-GN01이 이벤트 구독).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-DP01 칭량.
시나리오 ① 시험(tests/scenarios/s01_...)을 먼저 작성해 실패를 확인해라.
MT·EQ는 포트로만 호출하고, BT에는 CompleteGate 개념을 추가해 DispenseCompleteGate를 끼워라(BT 변경은 최소로, 변경 이유를 주석으로).
저울은 ScaleReader 인터페이스 + 시뮬레이터로 구현하고, 데모에서 무게를 조작할 수 있는 관리자 전용 API를 둬라.
```
