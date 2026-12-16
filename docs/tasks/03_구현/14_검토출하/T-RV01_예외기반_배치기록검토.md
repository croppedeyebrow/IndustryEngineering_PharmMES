# T-RV01 — 예외 기반 배치 기록 검토 (읽기 모델 · 예외 수집 · 검토 화면)

| 항목 | 내용 |
|---|---|
| 도메인 | RV 검토출하 (핵심, 순응자 읽기 모델) |
| 주차 | W9 (1~3일차) |
| 브랜치 | `feat/T-RV01-review-by-exception` |
| 선행 | T-DV02, T-SG02, T-GN01 (모든 이벤트 발행 컨텍스트) |
| 요구사항 | REQ-RV-001, REQ-RV-004, REQ-RV-005, REQ-RV-006 |
| 관련 시나리오 | ③ (검토 화면에 해당 일탈과 관련 기록만), 보조 "검토 시간" |

## 1. 목표
배치가 완료되면 QA가 검토를 시작하고, 화면에는 **정상 기록은 요약 숫자로만**, 예외(일탈·차단 시도·수기 입력·경고·예외 승인·서명 검증 실패·정정)만 항목으로 나타난다. 각 예외는 원본 기록·감사 이력으로 바로 이동한다.

## 2. 도메인 규칙
- INV-RV-1: 예외 유형(설정 가능): `DEVIATION`, `BLOCKED_ATTEMPT`, `MANUAL_ENTRY`(수기 칭량 등), `CORRECTION`(IPC 정정 등), `PARAM_OUT_OF_RANGE`, `HOLD_TIME_WARNING`, `HOLD_TIME_EXCEPTION`, `DIRTY_HOLD_EXCEEDED`, `SIGNATURE_INVALID`, `LINESIM_REJECTED`.
- INV-RV-2: 읽기 모델은 이벤트 구독 + 감사 원장(BLOCKED 행)으로 구성. 구독은 멱등, 재구축 가능(`rebuild` 명령: 감사·이벤트로부터 처음부터 다시 생성).
- INV-RV-3: 검토 시작 = QA + BT `StepQuery.BatchStatus = COMPLETED`(조회) → `BatchReview` 생성 + `ReviewStarted` 발행. BT가 정책으로 배치 `UNDER_REVIEW` 전이(INV-BT-19) — D03 결정 3: 이벤트 + 정책.
- INV-RV-4: 각 예외 항목은 QA가 "확인함"(acknowledge, 코멘트) 처리. 미확인 항목이 있으면 출하 결정 불가(T-RV02).
- INV-RV-5: 검토 지표: `total_record_count`(배치의 전체 기록 항목 수: 단계·칭량·IPC·서명·파라미터) vs `exception_count` → 검토 대상 감소율.
- INV-RV-6: 검토 시작 시 서명 일괄 검증(SG `VerifyAll`) 실행 → 실패는 `SIGNATURE_INVALID` 예외로 추가.

## 3. 시스템 설계
- 구독: `BatchCreated/Completed/Held/HoldReleased`, `StepStarted/Completed`, `DispenseCompleted`, `IpcResultRecorded`, `DeviationRaised/Closed`, `HoldTimeWarning/Exceeded/ExceptionApproved`, `ProcessParameterExcursion`, …
- BLOCKED 수집: 감사 원장 조회 포트 `AuditQuery.ByBatch(batchID, actions LIKE '%.BLOCKED')` — T-AU01에서 넣은 `audit_entry.batch_id` 컬럼 사용 — 2~8주차 작업이 배치 관련 행동에 batch_id를 빠짐없이 채웠는지 이 작업 시작 시 점검
- 사용 포트: BT `StepQuery.BatchStatus`, SG `VerifyAll`, DV `OpenByBatch` / 발행: `ReviewStarted`
- 감사 action: `review.started`, `review.item.acknowledged`

## 4. DB — `0023_rv_review.up.sql`
D05의 `review.batch_review`, `review.review_item` + `review.record_counter(batch_id, kind, count)`
- `review_item unique(batch_id, kind, ref_type, ref_id)` (멱등)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/review/domain/{review,item,classification}.go` | 예외 분류 규칙, 확인 규칙 |
| `internal/review/app/{projector,start_review,acknowledge,rebuild,queries}.go` | |
| `internal/review/adapter/events/*.go` | 구독 핸들러 |
| `internal/batch/app/start_review.go` | BT 측 명령 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/review/batches?state=` | QA | 200 검토 대기·진행 목록(예외 수 포함) | |
| POST | `/api/v1/review/batches/{batchId}/start` | QA | 200 | `RV_BATCH_NOT_COMPLETED` |
| GET | `/api/v1/review/batches/{batchId}` | QA | 200 {summary, exceptions[], metrics} | |
| POST | `/api/v1/review/items/{itemId}/acknowledge` {comment} | QA | 200 | `RV_INVALID_STATE` |
| POST | `/api/v1/review/rebuild` | ADMIN | 200 | |

## 7. 화면 (`/qa/review/{batchId}`) — 이 프로젝트의 얼굴
- 상단 요약: 배치·제품·레시피 버전·기간·상태, **"전체 기록 412건 중 검토 대상 6건 (98.5% 감소)"**
- 단위 공정별 접힌 요약 줄(정상: 초록 체크 + 건수) — 펼치면 전체 기록(필요할 때만)
- 예외 목록(심각도순): 유형 아이콘, 요약, 시각, 관련자, [원본 보기] [감사 이력] [확인함]
- 일탈 항목은 상태(미종결 빨강)와 함께
- 오른쪽 패널: 계보 미니 트리, 서명 검증 결과

## 8. 시험
- 단위: 이벤트 → 예외 분류 표
- 통합: `TestRV_REQ001_OnlyExceptionsListed`(정상 배치 = 예외 0, 시나리오 ③ 배치 = 일탈 + 관련 IPC FAIL 3), `TestRV_ProjectorIdempotent`, `TestRV_RebuildEqualsIncremental`, `TestRV_BlockedAttemptsIncluded`, `TestRV_SignatureTamper_AppearsAsException`
- 시나리오: s03 완성(검토 화면에 일탈만), 지표 계산 확인
- 화면: 요약 수치, 접기/펼치기, 확인 처리
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestRV_REQ004_CorrectionsListedAsExceptions`, `TestRV_REQ005_RecordPrintMarksCorrectedItems`, `TestRV_REQ006_ReductionRateComputed`(+ `docs/test-report/review-metrics.md`)

## 9. 완료 조건
- [ ] 시나리오 ③ 전체 통과
- [ ] rebuild 결과 = 증분 결과
- [ ] 정상 배치·예외 배치 각각 감소율 수치 `docs/test-report/review-metrics.md`

## 10. 하지 않는 것
출하 결정(T-RV02), 출하 리드타임 분석(심화).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-RV01 예외 기반 검토.
RV는 다른 컨텍스트 테이블을 읽지 말고 이벤트 구독과 감사·서명·일탈 조회 포트로만 읽기 모델을 만들어라.
rebuild(처음부터 재구축)와 증분 결과가 같음을 시험으로 증명해라.
감사 원장에서 배치별 BLOCKED 행을 찾는 방법(현재 규약으로 가능한지)을 먼저 확인하고 보고해라.
```
