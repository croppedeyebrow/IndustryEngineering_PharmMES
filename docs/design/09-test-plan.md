# 09 — 시험 계획

| 항목 | 내용 |
|---|---|
| 목적 | "무엇을 어떻게 증명할지"를 코드보다 먼저 확정: 시나리오 7개의 절차·기대 결과, 동시성·장애·무결성 통과 기준, 공통 시험 도구, 요구사항별 시험 배정 |
| 작업 | D07 · 브랜치 `docs/D07-test-plan` |
| 근거 | C05 시나리오, `docs/srs/SRS.md`, `06-state-machines.md`, `07-error-codes.md`, `08-erd.md`, ADR-002·003·004·006·007, 작업 문서 §시험 |
| 연관 | `docs/traceability.md`(T-OP02 자동 생성), `docs/test-report/`, `tests/scenarios`·`tests/load`·`tests/recovery` |
| 상태 | v1 동결(D08, 2026-12-17) — 이후 변경 규칙은 `10-design-review.md` §4 |

---

## 0. D07 결정

| # | 쟁점 | 결정 |
|---|---|---|
| 1 | 시험 이름 | **요구사항을 증명하는 시험만 ID 필수**(§6). 보조 시험(불변식·인프라)은 `Test<CTX>_<설명>` 허용 — 작업 문서의 기존 보조 시험은 그대로, 요구사항을 증명하는 6개만 이름 정정 |
| 2 | 시나리오 E2E 수준 | **Go API 수준**(`tests/scenarios`, 실제 DB + 앱 전체 HTTP). 브라우저 Playwright는 데모 화면 스모크 3개만 |
| 3 | 감사 동시 쓰기 기준 | 동시 200 쓰기: **seq 빈틈 0·체인 검증 통과 필수, 처리량 ≥ 500건/초**. 미달이면 ADR-004 "다시 볼 조건" 발동 |
| 4 | 품질 관문 | **추적표 관문**: MVP 요구사항 73개 모두 통과한 시험 또는 검사·시연·분석 기록이 있어야 v0.1.0. 커버리지 %는 보고만 |

---

## 1. 시험 전략

| 수준 | 범위 | 도구 | 위치 | 만드는 시점 |
|---|---|---|---|---|
| 도메인 단위 | 상태 전이표(06), 불변식, 순수 함수(Replay·판정) | Go `testing`, 표 기반 | `internal/<ctx>/domain/*_test.go` | 각 작업 |
| 통합 | 어댑터 SQL, 같은 tx 안 업무·감사·outbox, 제약 위반 | 실제 PostgreSQL 16(`testkit.NewDB`) | `internal/<ctx>/adapter/pg/*_test.go`, `app/*_test.go` | T-PL01부터 |
| API | HTTP 상태·problem 코드·`blockReasons`·멱등성·역할 | `httptest` + 실제 DB | `internal/<ctx>/adapter/http/*_test.go` | 각 작업 |
| 시나리오 E2E | C05 ①~⑦ (§2) | 앱 전체를 `httptest.Server`로 + 실제 DB + FakeClock | `tests/scenarios` | 기능 작업 + T-RV02에서 전부 초록 |
| 동시성·성능 | 동시 착수 1,000, 같은 키 1,000, 감사 동시 200, 착수 p95 | goroutine + 실제 DB + 리포터 | `tests/load` | T-AU01, T-BT03, T-DV01, T-RC02 |
| 장애 | 강제 종료 → 재시작(F1~F4) | 자식 프로세스 kill, 빌드 태그 `faultinject` | `tests/recovery` | T-PL02(F3), T-BT04 |
| 무결성 | 감사 직접 수정 → 탐지, 권한 | superuser 커넥션 | `internal/audit/...`, `tests/scenarios` ⑦ | T-AU02 |
| 경계 | import 규칙 R1~R7, SQL 스키마 참조 R8 | `go list`, 소스 스캔 | `internal/archtest` | S01 (R8은 S01에서 함께) |
| 화면 단위 | BlockedDialog·SignatureModal·카운트다운 | Vitest + Testing Library + MSW | `web/src/**` | 각 작업 |
| 화면 스모크 | 데모 화면 3개(§2-8) | Playwright | `web/e2e` | T-OP03 |
| 백업 복원 | pg_dump → 새 DB → 검증 | 스크립트 + Go 검증 | `scripts/`, `tests/ops` | T-OP01 |

### 1-1. 실행 명령 (ADR-006)

| 명령 | 내용 | 로컬 | CI(PR) | CI(야간·수동) |
|---|---|---|---|---|
| `pwsh scripts/task.ps1 check` | gofmt·golangci-lint·`go test -short ./...`(archtest 포함)·tsc·eslint·vitest | ✓ | ✓ | ✓ |
| `pwsh scripts/task.ps1 test` | `go test -count=1 ./...` (부하는 `-short` 축소판) | ✓ | ✓ | — |
| `pwsh scripts/task.ps1 e2e` | 깨끗한 DB → 시드 → `tests/scenarios` → `tests/recovery` → `tests/load`(전체) → 리포트 | ✓ | — | ✓ |

- `-short`: 동시성 100회·속성 시험 100 시퀀스. 전체: 1,000회·1,000 시퀀스(T-BT03·T-BT04).
- `go test`는 결과를 캐시하므로 archtest·통합 시험은 `-count=1`.
- 결과: `go test -json` → T-OP02가 `docs/traceability.md`·`docs/test-report/` 생성.

---

## 2. 시나리오 ①~⑦ (C05)

공통 사전조건: `testkit.NewDB` 깨끗한 DB → `testkit.Seed(t, seed.Demo)`(시드: 제품 PRD-A EFFECTIVE, 원료 10종·LOT 25, 설비 7·실 4, 사용자 admin·op1·op2·ver1·qa1·qa2) → `FakeClock` = `2027-03-02T09:00:00Z`. 모든 상태 변경 요청에 `Idempotency-Key`. 각 시나리오는 독립 DB.

### 2-1. ① 재시험일이 지난 부형제 — 칭량 스캔 차단
관련: REQ-MT-002, REQ-DP-001, REQ-AU-004 · 작업: T-MT01, T-DP01

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | PRD-A 배치 생성·발행(admin) → 칭량 지시 생성 확인. 시드 LOT `EXC-STARCH-L01`: RELEASED, `retest_date` = 어제 | `dispensing.dispense_order` 원료 수만큼 OPEN |
| 1 | op1 `POST /api/v1/dispensing/orders/{id}/scan {lotNo:"EXC-STARCH-L01", scaleId}` | **409** `DP_LOT_NOT_ELIGIBLE`, `blockReasons[0].code = RETEST_DATE_PASSED`, `alternatives` 1~3개(같은 원료·재시험일 빠른 순) |
| 검증 DB | | `dispensing.dispense_record` **0행**, LOT `qty_on_hand` 불변 |
| 검증 감사 | | `dispensing.scan.BLOCKED` **1행**(after.blockReasons 포함, actor = op1) |
| 2 | `alternatives[0]`로 스캔 → 칭량 기록(허용 오차 안) | 201, `MaterialConsumed` outbox 1건, 감사 `dispensing.record.confirmed` |

### 2-2. ② 과립 후 보관 시간 경고·초과 → QA 예외 승인 후 타정
관련: REQ-HT-001~003, REQ-BT-004, REQ-DV-001·002, REQ-SG-001 · 작업: T-HT01, T-BT02, T-SG01, T-DV01

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | 배치를 최종 혼합 직전까지 진행(`seed.BatchAt(stepCode:"FINAL_BLEND")`). H3 규칙 max 240분·warn 80% | |
| 1 | 최종 혼합 완료(op1, PERFORMED 서명) | `holdtime.hold_clock` H3 RUNNING, `deadline_at = 완료+240분` |
| 2 | FakeClock +193분 → 스케줄러 1회 실행 | `HoldTimeWarning` outbox **1건**, `warned_at` 기록. 다시 실행해도 추가 0 |
| 3 | FakeClock +48분(총 241분) → 스케줄러 | `HoldTimeExceeded` 1건 → 디스패처 → `deviation.deviation` 1행(source_type HOLD_TIME, MAJOR) → `BatchHoldRequested` → `batch.hold_state = ON_HOLD` |
| 4 | 타정 착수(op1) | **409**, `blockReasons`에 `BT_BATCH_ON_HOLD`·`HT_HOLD_TIME_EXCEEDED` **둘 다**(최상위 code는 게이트 순서상 `BT_BATCH_ON_HOLD`), 감사 `batch.step.start.BLOCKED` |
| 5 | qa1 `POST /api/v1/holdtime/clocks/{id}/exception {deviationId, signature(APPROVED)}` | 200, 시계 `EXCEPTION_APPROVED`, `signature.signature` APPROVED 1행 |
| 6 | qa1 `POST /api/v1/deviation/deviations/{id}/release-hold {signature}` | 200 → `BatchHoldReleaseRequested` → `hold_state = NONE` |
| 7 | 타정 착수(op1) | 200, 단계 IN_PROGRESS, 시계 `STOPPED` |

### 2-3. ③ 타정 중 정제 무게 연속 이탈 → 자동 일탈·보류·검토 표시
관련: REQ-QC-001·002, REQ-DV-001·002, REQ-BT-007, REQ-RV-001 · 작업: T-QC01, T-DV01, T-RV01

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | 타정 단계 IN_PROGRESS. 무게 규격 lsl 495·usl 505 mg, 연속 한도 3 | |
| 1 | IPC 무게 3회 입력 `values` 평균 510·511·512 (op1) | 3건 모두 201 `verdict FAIL`, 3번째 응답 `consecutiveFail = 3`. `IpcExcursionDetected` outbox **1건** |
| 2 | 같은 이벤트를 디스패처가 두 번 전달(시험에서 강제) | `deviation.deviation` **1행**(source_key `IPC:<series>:1`), MAJOR, `hold_state = ON_HOLD`, `batch_hold` 1행 |
| 3 | 타정 완료 또는 코팅 착수 시도 | **409** `BT_BATCH_ON_HOLD`, 감사 BLOCKED |
| 4 | 4번째 IPC FAIL 입력 | 일탈 추가 0(같은 구간), `IpcExcursionDetected` 추가 0 |
| 5 | `GET /api/v1/review/batches/{id}/items` | 예외 목록에 `DEVIATION` 1건 + `BLOCKED_ATTEMPT`(3단계) 포함, 정상 PASS 기록은 목록에 없음 |

### 2-4. ④ 단계 건너뛰기
관련: REQ-BT-003, REQ-AU-004 · 작업: T-BT02

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | 배치 발행, 칭량 완료, 혼합 READY(미착수) | |
| 1 | 과립 단계 착수(op1) | **409** `BT_SEQUENCE_VIOLATION` |
| 검증 | | 과립 단계 `state = PENDING`, `version` 불변, `batch_event`·outbox 추가 0, 감사 `batch.step.start.BLOCKED` 1행 |

### 2-5. ⑤ 청소 유효기간이 지난 설비
관련: REQ-EQ-001·002, REQ-BT-004 · 작업: T-EQ01, T-EQ02

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | 시드 혼합기 `MX-01`: CLEAN, `clean_expires_at` = 1시간 전. 혼합 단계 READY | |
| 1 | 혼합 착수 `{equipmentId: MX-01}` | **409** `EQ_CLEAN_EXPIRED`(ref.equipmentId, expiredAt), 설비 `cleaning_state = CLEAN` 그대로, 예약 없음 |
| 2 | 청소 기록(op1 수행 + ver1 확인 서명) | 201, `clean_expires_at = now + CEHT` |
| 3 | 혼합 착수 | 200, 설비 `IN_USE`(`in_use_step_id` = 혼합 단계), 감사 `equipment.reserved` + `batch.step.started` **같은 tx** |
| 4 | 혼합 완료 | 디스패처 후 설비 `DIRTY`, `dirty_since` 기록 |

### 2-6. ⑥ 미종결 일탈이 있는 배치의 출하 승인 시도
관련: REQ-RV-002·003, REQ-DV-003 · 작업: T-DV02, T-RV02

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | `seed.CompletedBatchWithOpenDeviation()` — 모든 단계 완료, MINOR 일탈 1건 OPEN(보류 없음) | |
| 1 | qa1 검토 시작 → 예외 항목 전부 확인 | 배치 `UNDER_REVIEW`(정책 후), 미확인 0 |
| 2 | qa2 출하 승인(APPROVED 서명) | **409** `RV_OPEN_DEVIATION_EXISTS`, 감사 `review.decision.BLOCKED`, 배치 `UNDER_REVIEW` 그대로, 서명 0 |
| 3 | 일탈 조사 착수 → 조사 입력 → 제출 → qa1 종결(담당자 ≠ qa1) | `DeviationClosed` |
| 4 | (종결이 새 예외를 만들면 확인) → qa2 출하 승인 | 200, `review.batch_review.state = RELEASED`, 서명 `meaning = APPROVED`·`display_meaning = 출하 승인`, 정책 후 배치 `RELEASED` |

### 2-7. ⑦ 감사 기록 직접 수정 후 검증
관련: REQ-AU-002·003, NFR-SEC-003 · 작업: T-AU02

| 단계 | 사전조건 / 절차 | 기대 결과 |
|---|---|---|
| 준비 | 시나리오 ④를 실행해 감사 행 N개 생성(seq 1..N) | |
| 1 | `mes_app` 커넥션으로 `UPDATE audit.audit_entry SET reason='x' WHERE seq=k` | 권한 오류(42501). 행 불변 |
| 2 | superuser 커넥션: 트리거 끄고 seq=k 행 `after` 수정 → 트리거 켬 | |
| 3 | qa1 `POST /api/v1/audit/verifications` | 200 `{ok:false, firstBrokenSeq:k, kind:"MODIFIED"}` |
| 4 | (변형) seq=k 삭제 / 체인 전체 재계산 | `GAP` at k / 외부 체크포인트 불일치로 탐지 |

### 2-8. 화면 스모크 (Playwright, T-OP03)
1. 칭량 화면: 시나리오 ① 스캔 → BlockedDialog에 사유·대체 LOT 표시
2. 작업자 화면: 시나리오 ② 카운트다운 주황(경고) → 빨강(초과) + 착수 차단 다이얼로그
3. QA 검토 화면: 시나리오 ⑥ 승인 차단 → 일탈 종결 후 SignatureModal로 승인

---

## 3. 보조 검증 — 측정 방법과 통과 기준

### 3-1. 동시성·성능

| 시험 | 방법 | 통과 기준 | 작업 |
|---|---|---|---|
| 동시 착수 | 같은 READY 단계에 서로 다른 키로 goroutine 1,000개 동시 요청 | 성공(200) **정확히 1**, 나머지 409(`BT_INVALID_STEP_STATE`/`BT_CONCURRENT_MODIFICATION`), 5xx 0, `batch_event`·`StepStarted` 1건, 데드락 0 | T-BT03 |
| 같은 키 재시도 | 같은 `Idempotency-Key`·같은 본문으로 1,000번 | 응답 본문 1,000개 동일, 감사·outbox·batch_event 각 1건 | T-BT03 |
| 착수 성능 (NFR-PERF-001) | 서로 다른 배치 단계 착수 1,000회를 동시 50으로 | **p95 < 200ms**(로컬 Docker PostgreSQL 16), p50·p99·처리량 기록 | T-BT03 |
| 잠금 방식 비교 | 낙관적(version) vs 로드 시 `FOR UPDATE`로 위 두 시험 | 성공률·p95·재시도 수를 ADR-002 결과 칸에 기록(기준 아님, 결정 근거) | T-BT03 |
| 감사 동시 쓰기 | 서로 다른 엔터티 감사 쓰기 200 동시 | **seq 빈틈 0, 체인 검증 통과, 처리량 ≥ 500건/초**, 직렬화 대기 p95 기록 → ADR-004 결과 칸 | T-AU01 |
| 일탈 중복 경쟁 | 같은 `IpcExcursionDetected`를 구독자 2개가 동시 처리 | `deviation` 1행(source_key unique), 보류 요청 1건 | T-DV01 |
| 유효화 경쟁 | 같은 레시피의 APPROVED 버전 2개를 동시 유효화 | EFFECTIVE 정확히 1(부분 unique) | T-RC02 |
| 설비 경쟁 | 서로 다른 배치 2개가 같은 설비로 동시 착수 | 성공 1, 다른 쪽 `EQ_IN_USE_BY_OTHER_BATCH` | T-EQ02 |
| 혼합 부하 | 착수·완료·IPC·보류를 섞어 5분 | 데드락 0, 5xx 0 | T-BT03 |

리포트: `tests/load/report.go` → `docs/test-report/concurrency.md` (p50/p95/p99, 코드 분포, 환경: CPU·PostgreSQL 버전·커밋 해시).

### 3-2. 장애 — 강제 종료 복구 (ADR-007)

하네스: `mes-api`를 `-tags faultinject`로 빌드해 자식 프로세스로 실행 → 요청 → `MES_FAULT` 지점에서 `os.Exit(137)` → 종료 확인 → 같은 DB로 재시작 → 검증.

| 지점 | 주입 | 재시작 후 통과 기준 | 작업 |
|---|---|---|---|
| **F1** 업무 tx 커밋 직전 | `MES_FAULT=before_commit:StartStep` | 단계·감사·outbox·batch_event·멱등성 키 **모두 변화 없음**. 같은 키 재요청 → 정상 성공 1회 | T-BT04 |
| **F2** 커밋 직후·응답 전 | `after_commit:StartStep` | 상태 변경 1회 반영. 같은 키 재요청 → **처음 응답 재생**, 부수효과 추가 0 | T-BT04 |
| **F3** 디스패처: 구독자 처리 후·`published_at` 기록 전 | `dispatcher_after_handle` | 재시작 후 같은 이벤트 재전달, 구독 결과 **1회**(inbox_dedup) | T-PL02, T-BT04 |
| **F4** (추가) 보관 시간 스케줄러: outbox 기록 tx 커밋 직전 | `before_commit:HoldTimeScheduler` | 재시작 후 다음 주기에 `HoldTimeExceeded` **정확히 1건**(`exceeded_at`과 outbox가 같은 tx) | T-HT01 |
| 시작 정합성 | 진행 중 배치 10개 상태에서 F2 반복 후 재시작 | 시작 점검 `Replay == Load` 전부 일치, `/readyz` 200. 시험용으로 테이블을 한 칸 어긋나게 만들면 `/readyz` 503 + 불일치 보고 | T-BT04 |
| 속성 시험 | 무작위 명령 시퀀스 1,000개(`-short` 100) | `Replay(events) == Load()` 전부 일치 | T-BT04 |

### 3-3. 무결성·보안

| 시험 | 방법 | 통과 기준 | 작업 |
|---|---|---|---|
| 앱 역할 권한 | `mes_app`으로 `audit.*`·`signature.signature`·`batch.batch_event` UPDATE·DELETE·TRUNCATE | 전부 권한 오류 | T-AU02 |
| 트리거 이중 방어 | 권한 있는 역할로 UPDATE | 트리거 예외 | T-AU01 |
| 변조 탐지 | 수정·삭제·재정렬·전체 재계산 4종 | 각각 `MODIFIED`·`GAP`·`REORDERED`·체크포인트 불일치, 첫 seq 정확 | T-AU02 |
| superuser 실행 방지 | superuser로 앱 기동 | `/readyz` 실패 | T-AU02 |
| 인증 전수 | 라우트 목록 전부를 무인증 호출 | `/healthz`·`/readyz`·로그인 외 전부 401 | T-ID01 |
| 경계 | archtest R1~R8 위반 예제 | 각 규칙 위반을 정확한 메시지로 실패 | S01 |

### 3-4. 추적·검토 지표·백업

| 시험 | 방법 | 통과 기준 | 작업 |
|---|---|---|---|
| 정·역추적 | 시드 배치 3개 완료 후 원료 LOT 하나로 정방향, 포장 LOT로 역방향 | 정방향 결과의 모든 포장 LOT에서 역방향으로 원 LOT 도달(속성 시험) | T-GN01 |
| 검토 지표 | 시나리오 ③ 배치의 전체 기록 수·예외 수 | `docs/test-report/review-metrics.md`에 감소율 기록(REQ-RV-006) | T-RV01, T-OP02 |
| 백업 복원 | e2e 후 `pg_dump` → 새 DB 복원 → 검증기 | 해시 체인 통과, 배치 수·감사 행 수·서명 수 일치(NFR-REL-001) | T-OP01 |

---

## 4. 상태 기계·에러 코드 → 시험 규칙

- **06 전이표**: 상태 기계마다 도메인 표 기반 시험 1개(`Test<CTX>_<대상>Transitions`). 전이표 1행 = 사례 1개, **금지 전이표 1행 = 사례 1개**. 감사 action은 app 통합 시험에서 `testkit.AssertAudit`로 확인.
- **07 에러 코드**: 차단 코드(403·409·422 업무 코드)마다 API 시험 최소 1개 — HTTP 상태 + `code` + `blockReasons` + `testkit.AssertBlocked`(BLOCKED 감사 1행). 게이트 다중 실패는 `blockReasons` 전부 + 최상위 code가 게이트 순서상 첫 번째임을 확인.
- **08 제약**: ★ 표시 unique·부분 unique·조건부 갱신마다 통합 시험에서 위반을 실제로 일으켜 확인(앱 검사 우회 시에도 DB가 막는지).

---

## 5. 공통 시험 도구

| 도구 | 역할 | 만드는 작업 |
|---|---|---|
| `testkit.NewDB(t)` | 마이그레이션 적용 템플릿 DB를 `CREATE DATABASE … TEMPLATE`로 복제, 시험 종료 시 삭제(병렬 안전) | T-PL01 |
| `testkit.FakeClock` | `platform.Clock` 구현, `Advance(d)`·`Set(t)` | T-PL02 |
| `testapp.NewApp(t, db, clock)` (`internal/testkit/testapp`) | 앱 전체를 `httptest.Server`로 조립(시나리오·API 시험), 디스패처·스케줄러 수동 `Tick()` | T-PL02 (컨텍스트 추가 시 확장) |
| `testkit.Seed(t, …)` / `seed.Demo` | 합성 데이터 빌더(제품·원료·LOT·설비·레시피·사용자), `seed.BatchAt(step)` 등 시나리오 준비 함수 | T-PL02 골격 → T-RC01·T-MT01·T-EQ01·T-BT01이 확장 |
| `testkit.AssertAudit(t, db, action, entityID)` | 감사 행 존재·actor·before/after·reason 확인 | T-AU01 |
| `testkit.AssertBlocked(t, resp, code)` | HTTP 상태·problem code·blockReasons + BLOCKED 감사 1행 | T-AU01 (problem 형식은 T-PL02) |
| `testapp.DispatchAll(t)` | outbox 미전달 이벤트를 즉시 전부 전달(중복 전달 옵션) | T-PL02 |
| `fault` 패키지 + 자식 프로세스 하네스 | 빌드 태그 `faultinject`, `MES_FAULT` 지점, kill·재시작 | T-PL02(F3) → T-BT04 |
| `tests/load/report.go` | 백분위·코드 분포 → `docs/test-report/concurrency.md` | T-BT03 (T-AU01이 먼저 쓰면 그때 생성) |
| archtest R8 스캐너 | `adapter/pg` SQL 문자열의 스키마 참조 검사 + 자가 시험 | S01 |
| `traceability` 생성기 | `go test -json` + §7 배정표 → `docs/traceability.md`, 관문 검사 | T-OP02 |

---

## 6. 시험 이름 규칙 (D07 결정 1 — SRS §8 확정)

| 종류 | 형식 | 추출되는 ID | 예 |
|---|---|---|---|
| 자기 컨텍스트 요구사항 | `Test<CTX>_REQ<NNN>_<설명>` | `REQ-<CTX>-NNN` | `TestBT_REQ003_StartOutOfSequence_Blocked_Audited` |
| 다른 컨텍스트 요구사항 | `Test<CTX>_REQ<다른CTX><NNN>_<설명>` | `REQ-<다른CTX>-NNN` | `TestEQ_REQDP004_ScaleWithoutTodayCheck_NotReady` |
| 비기능 | `Test<CTX>_NFR<분류><NNN>_<설명>` | `NFR-<분류>-NNN` | `TestAU_NFRSEC003_AppRolePrivilegesRevoked` |
| 운영 시험(T-OP) | `TestOP_NFR…` / `TestOP_REQ<CTX><NNN>_…` | 위와 같음 | `TestOP_NFRREL001_RestoreVerifiesChainAndCounts` |
| 시나리오 | `TestSC<NN>_<설명>` | (추적표가 아니라 시험 보고서의 시나리오 표로 보고) | `TestSC01_RetestExpiredExcipient_BlockedAtScan` |
| 보조(불변식·인프라) | `Test<CTX>_<설명>` | 없음 | `TestBT_ReplayEqualsLoad_Property` |

- `<CTX>`는 시험이 있는 패키지의 컨텍스트 코드(15개 중 하나) 또는 `OP`·`SC`.
- 추출 정규식: `^Test[A-Z]{2}_(REQ([A-Z]{2})?([0-9]{3})|NFR([A-Z]+)([0-9]{3}))_` — `REQ` 뒤 컨텍스트가 없으면 앞의 `<CTX>`를 쓴다.
- 한 시험이 요구사항 둘을 증명하면 시험을 둘로 나누거나 하위 시험(`t.Run("REQ-AU-004", …)`)으로 — 생성기는 최상위 이름만 읽으므로 **주 요구사항 하나**를 이름에 쓴다.

---

## 7. 요구사항별 시험 배정 (MVP 73개 — 빈칸 0)

방법: SRS의 검증 방법(T 시험 · I 검사 · D 시연 · A 분석). 🆕 = D07에서 새로 배정, ✎ = 기존 이름 정정. I·D·A 기록은 `docs/test-report/` 경로.

| 요구사항 | 방법 | 시험 이름 / 기록 | 작업 |
|---|---|---|---|
| REQ-AU-001 | T | `TestAU_REQ001_RecordInSameTx_RollbackLeavesNothing` | T-AU01 |
| REQ-AU-002 | T·I | `TestAU_REQ002_UpdateRejectedByTrigger`, `TestAU_REQ002_AppRoleCannotUpdate` / `inspection-audit-api.md`(수정·삭제 API 없음) | T-AU01, T-AU02 |
| REQ-AU-003 | T·D | `TestAU_REQ003_SuperuserTamper_DetectedAtExactSeq` / 시나리오 ⑦ | T-AU02 |
| REQ-AU-004 | T | `TestAU_REQ004_BlockedRecordedAfterRollback` | T-AU01 |
| REQ-AU-005 | T·D | 🆕 `TestAU_REQ005_EntityHistory_ChronologicalWithActors` | T-AU01 |
| REQ-AU-006 | T | 🆕 `TestID_REQAU006_UserRoleChanges_Audited` | T-ID01 |
| REQ-ID-001 | T | `TestID_REQ001_RoleGuard_Returns403` | T-ID01 |
| REQ-ID-002 | T | `TestID_REQ002_LocksAfterFiveFailures` | T-ID01 |
| REQ-ID-003 | T | `TestID_REQ003_ReauthFailure_CountsTowardLock`, ✎ `TestSG_REQID003_WrongPassword_NoSignature_AuditBlocked` | T-ID01, T-SG01 |
| REQ-ID-004 | T·I | 🆕 `TestID_REQ004_LoginIdNeverReused_UserNotDeletable` / `inspection-accounts.md` | T-ID01 |
| REQ-ID-005 | T | 🆕 `TestID_REQ005_ForbiddenCommand_BlockedAudited` | T-ID01 |
| REQ-SG-001 | T | `TestSG_REQ001_SignatureBoundToTargetHash` | T-SG01 |
| REQ-SG-002 | T | `TestSG_REQ002_SamePersonVerifyBlocked` | T-SG02 |
| REQ-SG-003 | T·D | 🆕 `TestSG_REQ003_DisplayShowsNameTimeMeaning` | T-SG02 |
| REQ-SG-004 | T | ✎ `TestSG_REQ004_Verify_DetectsChangedTarget` | T-SG01 |
| REQ-RC-001 | T | 🆕 `TestRC_REQ001_VersionStructureValidated` | T-RC01 |
| REQ-RC-002 | T | `TestRC_REQ002_OnlyDraftEditable` | T-RC01 |
| REQ-RC-003 | T | `TestRC_REQ003_ApprovalCreatesSignatureBoundToSnapshot`, `TestRC_REQ003_SelfApprovalBlocked` | T-RC02 |
| REQ-RC-004 | T | 🆕 `TestRC_REQ004_HoldRuleLimitsAndWarnThresholdValidated` | T-RC01 |
| REQ-BT-001 | T | `TestBT_REQ001_SnapshotUnaffectedByLaterRecipeChange` | T-BT01 |
| REQ-BT-002 | T | `TestBT_REQ002_ConcurrentCreate_UniqueBatchNo` | T-BT01 |
| REQ-BT-003 | T | `TestBT_REQ003_StartOutOfSequence_Blocked_Audited` | T-BT02 |
| REQ-BT-004 | T | 🆕 `TestBT_REQ004_StartGates_AllReasonsReturnedInOrder` | T-BT02 (게이트 추가 시 T-EQ02·T-HT01 확장) |
| REQ-BT-005 | T·A | `TestBT_REQ005_Concurrent1000_SingleWinner` / `concurrency.md` | T-BT03 |
| REQ-BT-006 | T | `TestBT_REQ006_SameKey1000_OneSideEffect` | T-BT03 |
| REQ-BT-007 | T | `TestBT_REQ007_OnHoldBlocksStartAndComplete`, `TestBT_REQ007_HeldBatch_StartBlocked` | T-BT02, T-DV01 |
| REQ-BT-008 | T·A | `TestBT_REQ008_CrashBeforeCommit_NoPartialState`, `TestBT_REQ008_CrashAfterCommit_IdempotentRetry` / `recovery.md` | T-BT04 |
| REQ-BT-009 | T | 🆕 `TestBT_REQ009_StepRecordsServerTimeActorEquipment` | T-BT02 |
| REQ-BT-010 | T | ✎ `TestBT_REQ010_ParamOutOfRange_EmitsExcursionEvent` | T-BT02 |
| REQ-BT-011 | T | 🆕 `TestBT_REQ011_PackagingComplete_AssignsLotNoAndRecordsMaterials` | T-GN01 |
| REQ-BT-012 | T | 🆕 `TestBT_REQ012_YieldRecordedWithTheoretical` | T-BT02 |
| REQ-MT-001 | T | 🆕 `TestMT_REQ001_LotStateTransitions` | T-MT01 |
| REQ-MT-002 | T | `TestMT_REQ002_RetestPassed_NotUsable` | T-MT01 |
| REQ-MT-003 | T | 🆕 `TestMT_REQ003_ReceiptRequiresMandatoryFields` | T-MT01 |
| REQ-MT-004 | T | 🆕 `TestMT_REQ004_PackagingLotSameEligibilityRules` | T-MT01 |
| REQ-DP-001 | T | `TestDP_REQ001_ExpiredRetestLot_Blocked_WithAlternatives` | T-DP01 |
| REQ-DP-002 | T | `TestDP_REQ002_OutOfTolerance_CannotConfirm` | T-DP01 |
| REQ-DP-003 | T | `TestDP_REQ003_Manual_RequiresReasonAndVerifier` | T-DP01 |
| REQ-DP-004 | T | `TestDP_REQ004_UncheckedScale_Blocked`, ✎ `TestEQ_REQDP004_ScaleWithoutTodayCheck_NotReady` | T-DP01, T-EQ01 |
| REQ-DP-005 | T | 🆕 `TestDP_REQ005_ConfirmCreatesLabelData` | T-DP01 |
| REQ-EQ-001 | T | `TestEQ_REQ001_CleanExpiresAfterCEHT` | T-EQ01 |
| REQ-EQ-002 | T | `TestEQ_REQ002_ExpiredEquipment_BlocksStart` | T-EQ02 |
| REQ-EQ-003 | T | `TestEQ_REQ003_PackagingWithoutClearance_Blocked` | T-EQ02 |
| REQ-EQ-004 | T | 🆕 `TestEQ_REQ004_DirtyHoldExceeded_FlaggedOnceAndEmitted` | T-EQ02 |
| REQ-EQ-005 | T·D | 🆕 `TestEQ_REQ005_UsageCleaningCheckHistoryChronological` | T-EQ01 |
| REQ-HT-001 | T | `TestHT_REQ001_ClockStartsOnStepCompleted_Idempotent` | T-HT01 |
| REQ-HT-002 | T·D | `TestHT_REQ002_WarningEmittedOnce` / 화면 스모크 2 | T-HT01 |
| REQ-HT-003 | T | `TestHT_REQ003_ExceededBlocksStart` | T-HT01 |
| REQ-QC-001 | T | `TestQC_REQ001_VerdictUsesSnapshotSpec` | T-QC01 |
| REQ-QC-002 | T | `TestQC_REQ002_ThreeConsecutiveFails_EmitsOnce` | T-QC01 |
| REQ-QC-003 | T | 🆕 `TestQC_REQ003_MeasurementMetadataAndPhysicalRange` | T-QC01 |
| REQ-DV-001 | T | `TestDV_REQ001_DuplicateExcursionEvent_SingleDeviation` | T-DV01 |
| REQ-DV-002 | T | `TestDV_REQ002_MajorPlacesHold` | T-DV01 |
| REQ-DV-003 | T | `TestDV_REQ003_CloseRequiresCompleteInvestigation` | T-DV02 |
| REQ-GN-001 | T | `TestGN_REQ001_ForwardFromMaterialLot` | T-GN01 |
| REQ-GN-002 | T | `TestGN_REQ002_BackwardFromPackagingLot` | T-GN01 |
| REQ-LS-001 | T·D | `TestLS_REQ001_ReplayNormalRun_StepsAndIpcRecorded` | T-LS01 |
| REQ-LS-002 | T·I | 🆕 `TestLS_REQ002_RawPayloadStored_ResultRecorded` / archtest(외부 타입이 `linesim` 밖에 없음) | T-LS01 |
| REQ-RV-001 | T·D | `TestRV_REQ001_OnlyExceptionsListed` / 화면 스모크 3 | T-RV01 |
| REQ-RV-002 | T | `TestRV_REQ002_OpenDeviationBlocksRelease_Audited` | T-RV02 |
| REQ-RV-003 | T | `TestRV_REQ003_ReleaseCreatesApprovedSignature` | T-RV02 |
| REQ-RV-004 | T | 🆕 `TestRV_REQ004_CorrectionsListedAsExceptions` | T-RV01 |
| REQ-RV-005 | T·D | 🆕 `TestRV_REQ005_RecordPrintMarksCorrectedItems` | T-RV01 |
| REQ-RV-006 | T·A | 🆕 `TestRV_REQ006_ReductionRateComputed` / `review-metrics.md` | T-RV01 |
| NFR-DI-001 | T·I | 🆕 `TestPL_NFRDI001_TimestampsFromServerClockUTC` / `inspection-clock.md`(DB `default now()` 없음) | T-PL02 |
| NFR-DI-002 | I·T | 🆕 `TestPL_NFRDI002_EachRequestCommittedImmediately` / `inspection-no-draft-batching.md` | T-PL02 |
| NFR-DI-003 | T | ✎ `TestQC_NFRDI003_CorrectionKeepsOriginal` | T-AU01, T-QC01 |
| NFR-SEC-001 | T | ✎ `TestID_NFRSEC001_AllRoutesRequireAuth` | T-PL01, T-ID01 |
| NFR-SEC-002 | T | 🆕 `TestSG_NFRSEC002_AdminOnlyUserCannotSign` | T-ID01, T-SG01 |
| NFR-SEC-003 | T·I | 🆕 `TestAU_NFRSEC003_AppRolePrivilegesRevoked` / `inspection-db-privileges.md` | T-AU02 |
| NFR-REL-001 | T·A | 🆕 `TestOP_NFRREL001_RestoreVerifiesChainAndCounts` / `backup-restore.md` | T-OP01 |
| NFR-REL-002 | I | `inspection-no-delete.md` (배치·감사 삭제 API·SQL DELETE 없음 확인, archtest R8 스캐너 재사용) | T-OP01 |
| NFR-PERF-001 | A | `concurrency.md` (`TestBT_NFRPERF001_StartStepP95` 부하 시험이 생성) | T-BT03 |

집계: 73개 = 기존 이름으로 이미 덮인 40개(그중 REQ-ID-003·REQ-DP-004는 보조 이름 정정 포함) + 🆕 새 배정 27개 + 이름 정정(✎)만으로 덮인 4개(REQ-SG-004·REQ-BT-010·NFR-DI-003·NFR-SEC-001) + 기록 2개(NFR-REL-002 검사, NFR-PERF-001 분석). 기존 시험 45개 중 REQ 이름 정정 6개.

**품질 관문(D07 결정 4)**: v0.1.0 태그 전 T-OP02 생성기가 위 표의 모든 행에 대해 "시험 통과" 또는 "기록 파일 존재"를 확인하고, 하나라도 없으면 실패. 커버리지 %는 `docs/test-report/coverage.md`에 보고만.

---

## 8. D07에서 바뀐 것 (→ 다른 문서 반영)

| # | 내용 | 반영 |
|---|---|---|
| 1 | 시험 이름 규칙 확정(다른 컨텍스트 REQ·NFR·OP·SC 형식) | SRS §8, traceability.md 머리 |
| 2 | 이름 정정 6개: `TestEQ_REQ_DP004_…`→`TestEQ_REQDP004_…`, `TestSG_REQ003_WrongPassword…`→`TestSG_REQID003_…`(REQ-SG-003은 표시 요구사항), `TestSG_Verify_DetectsChangedTarget`→`TestSG_REQ004_…`, `TestBT_ParamOutOfRange_…`→`TestBT_REQ010_…`, `TestQC_CorrectionKeepsOriginal`→`TestQC_NFRDI003_…`, `TestID_AllRoutesRequireAuth`→`TestID_NFRSEC001_…` | 해당 작업 문서 §8 |
| 3 | 🆕 배정 시험 26개를 담당 작업 문서 §8에 추가 | 해당 작업 문서 |
| 4 | 감사 동시 쓰기 통과 기준 ≥ 500건/초 | T-AU01, ADR-004 |
| 5 | 실패 주입 F4(보관 시간 스케줄러) 추가 | T-HT01 |
| 6 | 공통 도구 추가: `testkit.NewApp`, `testkit.DispatchAll` | T-PL02 |
| 7 | (S01) `NewApp`·`DispatchAll`은 `internal/testkit/testapp`으로 분리 — `internal/bootstrap` 조립을 호출, testkit 핵심은 앱을 몰라 컨텍스트 내부 시험에서 순환 없음. archtest R8 경로는 `adapter/pg` | S01 |
