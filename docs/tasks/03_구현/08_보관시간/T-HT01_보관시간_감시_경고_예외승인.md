# T-HT01 — 보관 시간 감시 · 경고 · 초과 차단 · QA 예외 승인 · 실시간 대시보드

| 항목 | 내용 |
|---|---|
| 도메인 | HT 보관시간 (핵심) |
| 주차 | W5 (3~5일차) |
| 브랜치 | `feat/T-HT01-hold-time` |
| 선행 | T-BT02, T-SG01, T-EQ02 |
| 요구사항 | REQ-HT-001, REQ-HT-002, REQ-HT-003, REQ-BT-004 |
| 관련 시나리오 | **② 과립 후 보관 시간 초과 직전·초과** |

## 1. 목표
레시피의 보관 규칙(예: 과립 완료 → 타정 착수 48h)마다 시계가 돌고, 남은 시간이 대시보드에 실시간 표시되며(경고 주황 → 초과 빨강), 초과 후 다음 단계는 QA 서명 예외 승인 없이는 착수되지 않는다.

## 2. 도메인 규칙
- INV-HT-1: `StepCompleted(from_step)` → 스냅샷의 보관 규칙마다 `HoldClock` 시작: `deadline = completed_at + max_minutes`, `warn_at = completed_at + max × warn_pct`. 멱등(같은 배치·규칙 1개).
- INV-HT-2: `StepStarted(to_step)` → 해당 시계 `STOPPED`(stopped_at 기록, 초과 여부 확정).
- INV-HT-3: 게이트: `now ≥ deadline` ∧ 예외 승인 없음 → `HT_HOLD_TIME_EXCEEDED`(남은/초과 시간 포함).
- INV-HT-4: 예외 승인 = QA `APPROVED` 서명 + 사유 + **연결된 일탈 ID 필수**(초과 시 생성된 일탈) → 시계 `EXCEPTION_APPROVED`, 게이트 통과.
- INV-HT-5: 상태 판정(`RUNNING/WARNING/EXCEEDED`)은 조회 시 Clock 계산. 단 **이벤트(`HoldTimeWarning`, `HoldTimeExceeded`)는 정확히 1회** 발행 — 스케줄러(30초 주기)가 `warn_at/deadline` 지난 시계를 찾아 발행·플래그 기록(`warned_at`, `exceeded_at`).
- INV-HT-6: `HoldTimeExceeded` → DV가 일탈 자동 생성(T-DV01에서 구독; 이 작업에서는 이벤트 발행까지).

## 3. 시스템 설계
- 구독: `StepCompleted`, `StepStarted` (BT)
- 제공: `HoldTimeGate`(BT 착수 게이트 Noop 교체), 조회 `ActiveClocks(filter)`
- 스케줄러: `internal/holdtime/app/ticker.go` — `FOR UPDATE SKIP LOCKED`로 다중 인스턴스 안전
- **SSE**: `internal/platform/sse/hub.go` 신설 — `GET /api/v1/stream?topics=holdtime` ; HT 이벤트를 화면으로 push. 카운트다운 자체는 화면이 `deadline`으로 계산(서버 시각 오프셋 보정: 응답 헤더 `Date`로 클라이언트-서버 시차 계산)
- 감사 action: `holdtime.clock.started|stopped|warned|exceeded|exception_approved`

## 4. DB — `0015_ht_holdtime.up.sql`
```sql
holdtime.hold_clock(id, batch_id, rule_key, from_step_code, to_step_code,
  started_at, warn_at, deadline_at, warned_at null, exceeded_at null, stopped_at null,
  state check (state in ('RUNNING','STOPPED','EXCEPTION_APPROVED')),
  exception_sig_id null, exception_deviation_id null, exception_reason null,
  unique(batch_id, rule_key))
-- index (deadline_at) where state='RUNNING' and exceeded_at is null
```
(WARNING/EXCEEDED는 계산 상태라 컬럼 없음, 이벤트 발행 여부만 `warned_at/exceeded_at`)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/holdtime/domain/clock.go` | 계산 상태, 게이트 판정, 예외 규칙 |
| `internal/holdtime/app/{on_step_events,ticker,approve_exception,queries,ports}.go` | |
| `internal/platform/sse/hub.go` | 토픽 구독·broadcast, 하트비트 |
| `internal/batch/adapter/gates/holdtime_gate.go` | Noop 교체 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/holdtime/clocks?active=true` | 로그인 | 200 [{batchNo, from, to, deadline, state}] | |
| POST | `/api/v1/holdtime/clocks/{id}/exception` {deviationId, signature} | QA | 200 | `HT_NOT_EXCEEDED`, `HT_DEVIATION_REQUIRED`, `SG_REAUTH_FAILED` |
| GET | `/api/v1/stream?topics=holdtime` | 로그인 | SSE | |
| (기존) start | | | | + `HT_HOLD_TIME_EXCEEDED` |

## 7. 화면
- `/op/dashboard` 보관 시간 위젯: 배치·구간·남은 시간 카운트다운, 정렬=마감 임박순; 경고 주황, 초과 빨강 + "초과 2h 13m"
- 배치 실행 화면: 다음 단계 카드에 남은 시간 배지
- `/qa/holdtime/exceptions`: 초과 시계 목록 → 연결 일탈 선택 → SignatureModal(APPROVED)
- SSE 끊김 시 재연결 + 10초 폴링 대체

## 8. 시험
- 단위: 계산 상태 경계(정확히 deadline 시각), 예외 규칙
- 통합(FakeClock): `TestHT_REQ001_ClockStartsOnStepCompleted_Idempotent`, `TestHT_REQ002_WarningEmittedOnce`, `TestHT_REQ003_ExceededBlocksStart`, `TestHT_ExceptionRequiresQASignatureAndDeviation`, `TestHT_Ticker_TwoInstances_EmitOnce`
- 시나리오: `tests/scenarios/s02_hold_time_test.go` — 과립 완료 → 시간 이동(경고) → 시간 이동(초과) → 착수 차단 → (T-DV01 이후) 일탈 생성 확인 → QA 예외 승인 → 착수 성공. DV 미구현 단계에서는 일탈 부분을 `t.Skip("T-DV01")`
- 화면: 카운트다운 색 전환, 서버 시차 보정
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): 실패 주입 F4 `before_commit:HoldTimeScheduler` — 재시작 후 `HoldTimeExceeded` 정확히 1건(09 §3-2)

## 9. 완료 조건
- [ ] 시나리오 ② (일탈 부분 제외) 통과, T-DV01 후 전체 통과
- [ ] 경고·초과 이벤트 정확히 1회 (스케줄러 2개 동시 실행 시험)
- [ ] SSE 허브 문서화 (토픽, 메시지 형식)

## 10. 하지 않는 것
보관 시간 위반 위험 예측 ML(V1), 일탈 생성(T-DV01).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-HT01 보관 시간.
WARNING/EXCEEDED는 Clock 기준 계산 상태이고, 이벤트 발행만 스케줄러가 정확히 1회 수행한다는 설계를 지켜라.
FakeClock으로 시간을 넘기는 시나리오 ② 시험을 먼저 작성하고, 일탈 부분은 T-DV01 전까지 Skip으로 표시해라.
SSE 허브는 platform에 두되 HT 외 컨텍스트도 토픽만 추가하면 쓰게 일반화해라.
```
