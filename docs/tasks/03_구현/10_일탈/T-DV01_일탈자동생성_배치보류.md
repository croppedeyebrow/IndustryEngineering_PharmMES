# T-DV01 — 일탈 자동 생성 · 수동 보고 · 배치 보류/해제 요청

| 항목 | 내용 |
|---|---|
| 도메인 | DV 일탈 (핵심) + BT 보류 처리 |
| 주차 | W6 (3~4일차) |
| 브랜치 | `feat/T-DV01-deviation-hold` |
| 선행 | T-QC01, T-HT01 |
| 요구사항 | REQ-DV-001, REQ-DV-002, REQ-BT-007 |
| 관련 시나리오 | **③ IPC 연속 이탈 → 일탈·보류**, ② 보관 초과 → 일탈 |

## 1. 목표
이탈 이벤트(IPC 연속 이탈, 보관 시간 초과, 공정 파라미터 이탈)가 오면 일탈이 **중복 없이** 자동 생성되고, MAJOR 이상이면 배치가 보류된다. 작업자도 수동으로 일탈을 보고할 수 있다.

## 2. 도메인 규칙
- INV-DV-1: 자동 생성 출처별 `source_key`로 중복 방지 — 예: `IPC:<series_id>:<excursion_seq>`, `HT:<clock_id>`, `PP:<step_id>:<param_code>`. `unique(source_key)`.
- INV-DV-2: 심각도 기본 매핑(설정 테이블): IPC 연속 이탈 → MAJOR, 보관 초과 → MAJOR, 공정 파라미터 이탈 → MINOR, 수동 → 보고자 선택.
- INV-DV-3: MAJOR·CRITICAL 생성 → `BatchHoldRequested{deviation_id}` 발행.
- INV-DV-4 (BT): 보류 요청 수신 → `batch.batch_hold` 행 추가 + `hold_state=ON_HOLD`. 보류 사유가 하나라도 열려 있으면 ON_HOLD 유지. 해제 요청 수신 → 해당 사유 `released_at`, 남은 사유 0이면 NONE. 멱등.
- INV-DV-5: 일탈 번호 `DEV-<YY>-<4자리>` 빈틈 없이.
- INV-DV-6: 생성 시 관련 기록 참조 목록(`refs`: IPC 결과 ID들, 시계 ID 등) 저장 — 검토 화면이 사용.

## 3. 시스템 설계
- 구독(DV): `IpcExcursionDetected`, `HoldTimeExceeded`, `ProcessParameterExcursion`
- 발행(DV): `DeviationRaised`, `BatchHoldRequested`
- 구독(BT): `BatchHoldRequested`, `BatchHoldReleaseRequested`(T-DV02에서 발행) → 발행 `BatchHeld`, `BatchHoldReleased`
- **보류 중 착수 경쟁**: 보류 이벤트 처리 전에 착수가 커밋될 수 있음(이벤트 지연 ~1초). 허용 여부 결정 — 권장: 허용하되 보류 후 해당 단계 **완료** 차단(INV-BT-7)으로 충분 — 결정 기록.
- 감사 action: `deviation.raised`, `batch.batch.held|hold_released`

## 4. DB — `0017_dv_deviation.up.sql` (+ batch 스키마)
```sql
deviation.deviation(id, dev_no unique, batch_id, source_type check (...), source_key unique,
  severity check (severity in ('MINOR','MAJOR','CRITICAL')), state, title, description,
  refs jsonb, raised_by, raised_at, version)
deviation.severity_policy(source_type, default_severity)
deviation.dev_no_counter(year, last_no)
batch.batch_hold(id, batch_id, reason_type, reason_ref_id, placed_at, released_at null)
-- unique(batch_id, reason_type, reason_ref_id)
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/deviation/domain/{deviation,severity,numbering}.go` | |
| `internal/deviation/app/{raise_auto,raise_manual,queries,ports}.go` | |
| `internal/deviation/adapter/events/{ipc,holdtime,param}_handlers.go` | 출처별 번역 → RaiseAuto |
| `internal/batch/domain/hold.go` | 보류 사유 집합 규칙 |
| `internal/batch/adapter/events/hold_handlers.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/deviation/deviations` {batchId, title, description, severity} | OPERATOR 이상 | 201 | |
| GET | `/api/v1/deviation/deviations?batchId=&state=&severity=` | 로그인 | 200 | |
| GET | `/api/v1/deviation/deviations/{id}` | 로그인 | 200 (refs 포함) | |

## 7. 화면
- 배치 실행 화면 상단 보류 배너(보라): "보류 중 — DEV-26-0003 정제 무게 연속 이탈" → 일탈 상세 링크
- `/op/deviations/new`: 수동 보고 폼
- `/qa/deviations`: 목록(상태·심각도·배치·출처 필터), 상세(출처 기록 링크·관련 IPC 그래프)
- SSE 토픽 `deviation` 추가 → QA 화면 새 일탈 알림

## 8. 시험
- 통합: `TestDV_REQ001_DuplicateExcursionEvent_SingleDeviation`(같은 이벤트 2회 + 동시 2개), `TestDV_REQ002_MajorPlacesHold`, `TestBT_HoldReasons_MultipleThenPartialRelease_StaysOnHold`, `TestBT_REQ007_HeldBatch_StartBlocked`
- 시나리오: `tests/scenarios/s03_ipc_excursion_test.go` 완성 (일탈 1건, ON_HOLD, 착수 `BT_BATCH_ON_HOLD`), `s02` Skip 해제
- 화면: 보류 배너, 알림

## 9. 완료 조건
- [ ] 시나리오 ③(검토 화면 부분 제외), ② 전체 통과
- [ ] 일탈 중복 생성 경쟁 시험 통과
- [ ] 보류 중 착수 경쟁 처리 방식 결정 기록

## 10. 하지 않는 것
조사·CAPA·종결·보류 해제(T-DV02), 유사 사례 검색(심화).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-DV01 일탈 자동 생성·배치 보류.
DV는 batch 테이블을 직접 바꾸지 말고 BatchHoldRequested 이벤트로만 요청해라(C02 §4-4).
source_key 유일 제약으로 중복을 막고, 같은 이벤트가 두 번·동시에 와도 일탈 1건임을 시험으로 증명해라.
§3의 '보류 이벤트 지연 중 착수' 문제에 대한 선택지를 제시하고 내 결정을 받아라.
```
