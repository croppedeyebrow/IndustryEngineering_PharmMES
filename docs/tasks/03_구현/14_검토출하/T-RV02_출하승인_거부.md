# T-RV02 — 출하 승인 · 거부 (QA 서명 · 미종결 일탈 차단)

| 항목 | 내용 |
|---|---|
| 도메인 | RV 검토출하 (핵심) + BT 최종 상태 |
| 주차 | W9 (4~5일차) |
| 브랜치 | `feat/T-RV02-batch-release` |
| 선행 | T-RV01 |
| 요구사항 | REQ-RV-002, REQ-RV-003 |
| 관련 시나리오 | **⑥ 미종결 일탈이 있는 배치의 출하 승인 시도** |

## 1. 목표
QA가 검토를 마친 배치를 전자 서명으로 출하 승인 또는 거부한다. 미종결 일탈·미확인 예외·보류가 있으면 승인할 수 없다.

## 2. 도메인 규칙
- INV-RV-7: 승인 선행조건(모두 평가, 사유 전부 반환):
  - 미종결 일탈 0 (`DV.OpenByBatch` — **읽기 모델이 아니라 DV 포트로 결정 시점에 직접 확인**, 이벤트 지연에 의한 오판 방지) → `RV_OPEN_DEVIATION_EXISTS`
  - 미확인 예외 0 → `RV_UNACKNOWLEDGED_EXCEPTIONS`
  - 배치 보류 아님 → `RV_BATCH_ON_HOLD`
  - 서명 검증 실패 0 → `RV_SIGNATURE_INVALID`
- INV-RV-8: 승인 = QA `APPROVED` 서명(의미 표시 "출하 승인"), 거부 = QA `APPROVED` 서명 + 사유("출하 거부"). 서명 대상 = 검토 요약 스냅샷(예외 목록·확인 내역·지표 포함).
- INV-RV-9: 결정은 1회, 번복 불가(MVP). `BatchReleased`/`BatchRejected` 발행 → BT 정책이 배치 `RELEASED`/`REJECTED` 전이(INV-BT-19, D03 결정 3).
- INV-RV-10: 결정자는 해당 배치의 단계 수행자·확인자가 아니어야 함(독립성) — `RV_NOT_INDEPENDENT`.

## 3. 시스템 설계
- 사용 포트: DV `OpenByBatch`, BT `StepQuery.HoldState`, SG `Sign`, `VerifyAll` / 발행: `BatchReleased`, `BatchRejected`
- 발행: `BatchReleased`, `BatchRejected` (GN 노드 상태 갱신)
- 트랜잭션: 선행조건 확인(DV·BT 조회)과 결정 기록을 같은 tx에서 — DV 조회 포트도 호출자 tx를 받거나, 결정 직전 `FOR SHARE`로 일탈 행 잠금(경쟁: 승인하는 순간 새 일탈 생성) → 결정 기록
- 감사 action: `review.decided`, `batch.batch.released|rejected`, `review.decision.BLOCKED`

## 4. DB — `0024_rv_decision.up.sql`
- `review.batch_review`: `decision check (decision in ('RELEASED','REJECTED'))`, `decided_by, decided_at, decided_sig_id, decision_reason`
- (BT 소관) `batch.batch.decided_at`, `review_id`는 **BT가 `BatchReleased/Rejected` 정책으로 채운다** — RV는 BT 테이블에 쓰지 않음(D05, INV-BT-19)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/review/domain/decision.go` | 선행조건 평가(사유 누적), 독립성 규칙 |
| `internal/review/app/{release,reject}.go` | |
| `internal/batch/app/{release,reject}.go` | BT 최종 전이 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/review/batches/{batchId}/release-readiness` | QA | 200 {ready, reasons[]} | |
| POST | `/api/v1/review/batches/{batchId}/release` {signature} | QA | 200 | 409 `RV_OPEN_DEVIATION_EXISTS`, `RV_UNACKNOWLEDGED_EXCEPTIONS`, `RV_BATCH_ON_HOLD`, `RV_SIGNATURE_INVALID`, `RV_NOT_INDEPENDENT` |
| POST | `/api/v1/review/batches/{batchId}/reject` {signature(reason 필수)} | QA | 200 | |

## 7. 화면
- 검토 화면 하단 결정 패널: 준비 상태 체크리스트(각 조건 초록/빨강 + 이동 링크) → [출하 승인] [출하 거부]
- 조건 미충족이어도 버튼은 누를 수 있음(서버 차단 시연 — 시나리오 ⑥) 단 경고 표시
- 결정 후 배치 상세에 큰 결과 배지 + SignatureBadge
- `/qa/review` 목록: 결정 완료 필터

## 8. 시험
- 단위: 선행조건 사유 누적, 독립성
- 통합: `TestRV_REQ002_OpenDeviationBlocksRelease_Audited`, `TestRV_REQ003_ReleaseCreatesApprovedSignature`, `TestRV_DeviationRaisedConcurrentlyWithRelease_NoReleaseWithOpenDeviation`(경쟁), `TestRV_DecisionIsFinal`, `TestRV_PerformerCannotRelease`
- 시나리오: `tests/scenarios/s06_open_deviation_release_test.go` — 차단 → 일탈 종결 → 예외 확인 → 승인 성공

## 9. 완료 조건
- [ ] 시나리오 ⑥ 통과
- [ ] 승인-일탈 생성 경쟁 시험 통과
- [ ] 7개 시나리오 전부 `pwsh scripts/task.ps1 e2e`로 통과 (이 시점에 처음으로 전부 초록)

## 10. 하지 않는 것
조건부 출하, 출하 번복, ERP 출하 전송(모의 이벤트만).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-RV02 출하 승인.
미종결 일탈 확인은 읽기 모델이 아니라 결정 시점에 DV 포트로 직접 확인하고, 승인과 새 일탈 생성이 경쟁하는 경우를 시험으로 막아라.
선행조건은 모두 평가해 사유를 전부 돌려주고, 시나리오 ⑥ 시험을 먼저 작성해라.
```
