# T-QC01 — IPC 입력 · 규격 판정 · 연속 이탈 감지

| 항목 | 내용 |
|---|---|
| 도메인 | QC 품질IPC (지원) |
| 주차 | W6 (1~2일차) |
| 브랜치 | `feat/T-QC01-ipc` |
| 선행 | T-BT02 |
| 요구사항 | REQ-QC-001, REQ-QC-002, REQ-QC-003 |
| 관련 시나리오 | **③ 타정 중 정제 무게 연속 이탈** (감지까지) |

## 1. 목표
타정·코팅 단계 진행 중 작업자가 IPC(정제 무게·경도·두께·마손도)를 입력하면 즉시 규격 판정되고, 같은 시험 항목이 연속 N회 규격 밖이면 `IpcExcursionDetected`가 발행된다.

## 2. 도메인 규칙
- INV-QC-1: IPC 입력은 해당 단계가 `IN_PROGRESS`일 때만 — BT 조회 포트 `StepState(batchID, stepID)`로 확인 → 아니면 `QC_STEP_NOT_IN_PROGRESS`.
- INV-QC-2: 판정: `lsl ≤ value ≤ usl` → `PASS`, 아니면 `FAIL`. 규격은 배치 스냅샷의 `recipe_ipc_spec` (BT 조회 포트 `IpcSpecs(batchID, stepCode)`).
- INV-QC-3: 샘플 단위 입력(`sample_no` 증가). 정제 무게처럼 n개 측정 → **샘플 평균 1값으로 판정, 개별값 저장**(D03 확정).
- INV-QC-4: 연속 이탈: 같은 (batch, step, test_code)에서 최근 연속 FAIL 수 ≥ `consecutive_limit`(기본 3) → `IpcExcursionDetected{consecutive_count, result_ids}` **이 구간에서 1회만** 발행(PASS가 나오면 구간 초기화).
- INV-QC-5: 입력값 정정은 원본 유지 + 정정 행 추가(사유 필수) — 덮어쓰기 금지. 판정은 최신 유효값 기준.

## 3. 시스템 설계
- 애그리거트: `IpcSeries`(batch·step·test 단위 — 연속 판정 불변식 경계) ⊃ `IpcResult`
- 사용 포트: BT `StepState`, `IpcSpecs` (BT에 추가 — 읽기 전용 조회)
- 발행: `IpcResultRecorded`, `IpcExcursionDetected`
- 동시 입력(두 작업자) 시 연속 판정 일관성: `IpcSeries` 행 `FOR UPDATE`
- 감사 action: `quality.ipc.recorded|corrected`, `quality.ipc.excursion_detected`

## 4. DB — `0016_qc_ipc.up.sql`
```sql
quality.ipc_series(id, batch_id, step_id, test_code, consecutive_fail int default 0,
  excursion_open bool default false, version, unique(batch_id, step_id, test_code))
quality.ipc_result(id, series_id, sample_no, values numeric[], value numeric, verdict check (verdict in ('PASS','FAIL')),
  lsl, usl, uom, corrects_id uuid null, correction_reason, recorded_by, recorded_at)
```
(lsl/usl를 결과 행에 복사 — 판정 근거를 기록 자체에 남김)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/quality/domain/{series,result,verdict}.go` | 판정·연속 카운트·구간 1회 발행 |
| `internal/quality/app/{record_ipc,correct_ipc,queries,ports}.go` | |
| `internal/batch/app/queries.go` (추가) | StepState, IpcSpecs 조회 포트 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/quality/batches/{batchId}/steps/{stepId}/ipc` | 로그인 | 200 시험별 시리즈·결과·규격 | |
| POST | `/api/v1/quality/batches/{batchId}/steps/{stepId}/ipc` {testCode, values[]} | OPERATOR | 201 {verdict, consecutiveFail} | `QC_STEP_NOT_IN_PROGRESS`, `QC_UNKNOWN_TEST` |
| POST | `/api/v1/quality/ipc/{resultId}/corrections` {values[], reason} | OPERATOR | 201 | `AU_REASON_REQUIRED` |

## 7. 화면 (`/op/batches/{id}/steps/{stepId}/ipc`)
- 시험 항목 탭(무게·경도·두께·마손도), 규격 범위 표시
- 입력 → 즉시 PASS(초록)/FAIL(빨강), 연속 FAIL 카운터 "2/3"
- 관리도(간단한 선 그래프: 값 + LSL/USL 선) — dataviz 원칙(색만으로 구분하지 않기)
- 3회째 FAIL 시 "자동 일탈 생성됨, 배치 보류" 배너 (T-DV01 이후 실제 동작)

## 8. 시험
- 단위: 판정 경계, 연속 카운트(FAIL FAIL PASS FAIL FAIL FAIL → 1회 발행), 구간 중복 발행 없음
- 통합: `TestQC_REQ001_VerdictUsesSnapshotSpec`, `TestQC_REQ002_ThreeConsecutiveFails_EmitsOnce`, `TestQC_ConcurrentInputs_ConsistentCount`, `TestQC_NFRDI003_CorrectionKeepsOriginal`
- 화면: 카운터, 관리도 렌더
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestQC_REQ003_MeasurementMetadataAndPhysicalRange`

## 9. 완료 조건
- [ ] 연속 이탈 이벤트가 구간당 정확히 1회
- [ ] 정정 시 원본 보존, 감사 before/after
- [ ] 시나리오 ③의 감지 부분 시험 통과(일탈·보류는 T-DV01)

## 10. 하지 않는 것
일탈 생성·보류(T-DV01), 설비 자동 수집(V1 LineSim 본판 — MVP-0는 T-LS01), SPC 규칙(Western Electric 등).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-QC01 IPC.
연속 이탈 감지는 IpcSeries 애그리거트의 불변식으로 두고, 이벤트가 구간당 1회만 나가는 것을 표 기반 단위 시험으로 증명해라.
규격은 배치 스냅샷에서 BT 조회 포트로 가져오고, 판정 근거(lsl/usl)를 결과 행에 복사해라.
```
