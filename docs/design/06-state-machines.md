# 06 — 상태 기계

| 항목 | 내용 |
|---|---|
| 목적 | 8개 상태 기계의 상태·전이·가드·이벤트·감사 action·에러 코드를 표로 확정. 표 한 행 = 도메인 표 기반 시험 한 사례 |
| 작업 | D04 · 브랜치 `docs/D04-state-machines` |
| 근거 | D04 초안, `05-domain-model.md`(불변식·정책), `04-context-map.md`(이벤트), 작업 문서 T-* §상태·API |
| 연관 | `07-error-codes.md`(코드·HTTP), D05 ERD(상태 컬럼·check 제약), D07 시험 계획 |
| 상태 | v1 동결(D08, 2026-12-17) — 이후 변경 규칙은 `10-design-review.md` §4 |

---

## 0. 공통 규칙

### 0-1. 표 형식 (모든 상태 기계 동일)

| 열 | 뜻 |
|---|---|
| 현재 | 전이 전 저장 상태. `—` = 아직 없음(생성) |
| 명령 / 이벤트 | 🟦 명령(행위자 역할) 또는 🟧 구독 이벤트(정책) 또는 ⏱ 스케줄러 |
| 다음 | 전이 후 저장 상태 |
| 가드 | 모두 참이어야 전이. 실패 시 에러 코드 열의 코드 |
| 발행 이벤트 | 같은 tx에서 outbox에 쓰는 이벤트 |
| 감사 action | 같은 tx에서 쓰는 감사 action (`<ctx>.<대상>.<과거형>`) |
| 에러 코드 | 가드 실패 코드(`07-error-codes.md`). 차단은 tx 롤백 후 별도 tx로 BLOCKED 감사 |

### 0-2. 감사 action 이름 규칙
- 성공: `<ctx>.<대상>.<과거형 동사>` — 예 `batch.step.started`, `recipe.version.approved`
- 차단: `<ctx>.<대상>.<명령>.BLOCKED` (명령이 대상 이름과 같으면 생략) — 예 `batch.step.start.BLOCKED`, `dispensing.scan.BLOCKED`(C05 ①), `review.decision.BLOCKED`
- 정책(이벤트 구독)으로 일어난 전이는 행위자 `system` + `cause_event_id` (INV-AU-2)

### 0-3. 시간 기반 판정 (D04 결정 3 — 조회 시 계산, 스케줄러는 1회성 이벤트·플래그만)

| 판정 | 방식 | 저장 상태를 바꾸나 | 스케줄러 역할 | 이유 |
|---|---|---|---|---|
| 원료 재시험일·사용기한 경과 | 조회 시 `Clock.Now()`로 계산 (INV-MT-2) | 아니요 (`EXPIRED` 상태 없음) | 없음 | 스케줄러 지연이 곧 오판(만료 LOT 사용)이 됨. 계산이면 항상 정확 |
| 설비 청소 유효기간(CEHT) 만료 | 조회 시 `now ≥ clean_expires_at` (INV-EQ-1) | 아니요 (`CLEAN` 유지, 사용 가능 = 거짓) | 없음 | 위와 같음. 시나리오 ⑤를 FakeClock으로 시험 가능 |
| 사용 후 미청소(DEHT) 초과 | 조회 시 계산 + 1회 플래그 | 상태는 `DIRTY` 유지, `dirty_hold_exceeded=true` 기록 | 1회 플래그 + `DirtyHoldExceeded` 발행 | 청소 후에도 "초과했었다"는 사실이 검토 예외로 남아야 함 |
| 보관 시간 경고·초과 | 조회 시 `RUNNING/WARNING/EXCEEDED` 계산 (INV-HT-5) | 아니요 (`RUNNING` 유지, `warned_at`·`exceeded_at`만 기록) | 1회 `HoldTimeWarning`·`HoldTimeExceeded` 발행 | 게이트(착수 차단)는 계산으로 즉시 정확, 일탈 생성·알림은 이벤트가 필요 |
| 세션 유휴 만료 | 요청 시 `now − last_seen_at ≥ 15분` 계산 | 아니요 | (선택) 만료 세션 정리 | — |
| 계정 잠금 해제 | 로그인 시 `now ≥ locked_until` 계산 | 아니요 | 없음 | — |

스케줄러 주기 30초. 스케줄러가 늦어도 **차단 판정은 틀리지 않고**, 늦는 것은 알림·일탈 생성뿐이다.

### 0-4. 표 기반 시험으로 옮기는 법

```go
// internal/batch/domain/step_transition_test.go — 개념 코드
func TestBT_StepTransitions(t *testing.T) {
    cases := []struct {
        name    string
        from    StepState          // 표의 "현재"
        cmd     Command            // 표의 "명령"
        setup   func(*Batch)       // 가드를 참/거짓으로 만드는 준비
        want    StepState          // 표의 "다음" (실패면 from과 같음)
        events  []string           // 표의 "발행 이벤트"
        errCode string             // 표의 "에러 코드" ("" = 성공)
    }{
        {"READY→IN_PROGRESS", READY, StartStep{}, gatesPass, IN_PROGRESS, []string{"StepStarted"}, ""},
        {"PENDING 착수 금지", PENDING, StartStep{}, nil, PENDING, nil, "BT_SEQUENCE_VIOLATION"},
        // … 표의 행마다 1개, 금지 전이 표의 행마다 1개
    }
    // …
}
```
감사 action은 도메인 시험이 아니라 app 통합 시험(실제 DB)에서 확인한다.

---

## 1. Batch (BT) — 진행 상태 축 + 보류 축

```mermaid
stateDiagram-v2
    [*] --> CREATED: CreateBatch
    CREATED --> ISSUED: IssueBatch
    CREATED --> CANCELLED: CancelBatch(사유)
    ISSUED --> IN_PROGRESS: 첫 단계 착수
    IN_PROGRESS --> COMPLETED: 마지막 단계 완료
    COMPLETED --> UNDER_REVIEW: 🟧 ReviewStarted
    UNDER_REVIEW --> RELEASED: 🟧 BatchReleased
    UNDER_REVIEW --> REJECTED: 🟧 BatchRejected
    RELEASED --> [*]
    REJECTED --> [*]
    CANCELLED --> [*]
```

### 1-1. 진행 상태 (`state`)

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 CreateBatch (ADMIN) | CREATED | 제품의 EFFECTIVE 레시피 존재, 계획 수량 > 0 | `BatchCreated` | `batch.batch.created` | `BT_NO_EFFECTIVE_RECIPE`, `BT_INVALID_QTY` |
| CREATED | 🟦 IssueBatch (ADMIN) | ISSUED (첫 단계 READY) | — | `BatchIssued` | `batch.batch.issued` | `BT_INVALID_STATE` |
| CREATED | 🟦 CancelBatch (ADMIN, 사유) | CANCELLED | 사유 있음 | `BatchCancelled` | `batch.batch.cancelled` | `AU_REASON_REQUIRED` |
| ISSUED | 🟦 StartStep(첫 단계) | IN_PROGRESS | Step 표 §2 가드 | `StepStarted` | `batch.step.started` | Step 표 참조 |
| IN_PROGRESS | 🟦 CompleteStep/VerifyStep(마지막 단계) | COMPLETED | Step 표 §2 가드 | `StepCompleted`, `BatchCompleted` | `batch.step.completed`, `batch.batch.completed` | Step 표 참조 |
| COMPLETED | 🟧 `ReviewStarted` | UNDER_REVIEW | — | — | `batch.batch.review_started` | (정책 실패 → dead-letter) |
| UNDER_REVIEW | 🟧 `BatchReleased` | RELEASED | — (보류 여부는 RV가 결정 시점에 확인) | — | `batch.batch.released` | (정책 실패 → dead-letter) |
| UNDER_REVIEW | 🟧 `BatchRejected` | REJECTED | — | — | `batch.batch.rejected` | (정책 실패 → dead-letter) |

**금지 전이**

| 현재 | 시도 | 결과 |
|---|---|---|
| ISSUED 이후 | CancelBatch | `BT_INVALID_STATE` (MVP: 발행 후 취소 없음 — INV-BT-4) |
| CREATED 외 | IssueBatch | `BT_INVALID_STATE` |
| CREATED, COMPLETED 이후 | StartStep·CompleteStep | `BT_INVALID_STATE` |
| COMPLETED 외 | 🟧 ReviewStarted | 처리 실패 → dead-letter + 경고 (INV-BT-19) |
| UNDER_REVIEW 외 | 🟧 BatchReleased·BatchRejected | 처리 실패 → dead-letter + 경고 (INV-BT-19) |
| RELEASED·REJECTED·CANCELLED | 모든 명령 | `BT_INVALID_STATE` (종결 상태) |
| 어떤 상태든 | 이전 상태로 되돌리기 | 명령 없음 |

### 1-2. 보류 축 (`hold_state`) — 진행 상태와 독립

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| NONE | 🟧 `BatchHoldRequested` | ON_HOLD | 같은 `deviation_id`의 열린 보류 없음(있으면 no-op) | `BatchHeld` | `batch.batch.held` | — |
| ON_HOLD | 🟧 `BatchHoldRequested`(다른 일탈) | ON_HOLD (보류 사유 추가) | 위와 같음 | `BatchHeld` | `batch.batch.held` | — |
| ON_HOLD | 🟧 `BatchHoldReleaseRequested` (남은 사유 ≥ 1) | ON_HOLD | 해당 사유가 열려 있음(없으면 no-op + 경고) | `BatchHoldReleased`(remaining > 0) | `batch.batch.hold_released` | — |
| ON_HOLD | 🟧 `BatchHoldReleaseRequested` (마지막 사유) | NONE | 위와 같음 | `BatchHoldReleased`(remaining = 0) | `batch.batch.hold_released` | — |

- **진행 상태와 무관하게 받는다**(D04 결정 4). `RELEASED`·`REJECTED`·`CANCELLED` 배치에 보류 요청이 오면 기록 + `ON_HOLD` + `post_decision_hold=true` 경고 표시. 리콜 판단은 MVP 범위 밖.
- `ON_HOLD`일 때 막히는 것: 단계 착수·완료·확인(`BT_BATCH_ON_HOLD`), 출하 승인(RV `RV_BATCH_ON_HOLD`). **막히지 않는 것**: 진행 중 단계의 기록 입력(즉시 커밋 원칙 NFR-DI-002), IPC 입력, 검토 시작.
- 보류 해제 명령은 BT에 없다. 해제는 DV의 `BatchHoldReleaseRequested`로만(C02 §4-4).

---

## 2. Step (BT) — `PENDING → READY → IN_PROGRESS → COMPLETED`

```mermaid
stateDiagram-v2
    [*] --> PENDING
    [*] --> READY: 첫 단계(IssueBatch)
    PENDING --> READY: 직전 단계 COMPLETED(같은 tx)
    READY --> IN_PROGRESS: StartStep
    IN_PROGRESS --> IN_PROGRESS: SaveRecords / CompleteStep(확인 필요 → 수행 서명만)
    IN_PROGRESS --> COMPLETED: CompleteStep(확인 불필요) / VerifyStep
    COMPLETED --> [*]
```

D04 결정 2: **확인 대기 상태를 두지 않는다.** 확인 필요 단계(`requires_verification`)는 수행 서명 후에도 `IN_PROGRESS`이고, `performed_sig_id`가 있으면 "확인 대기"로 표시한다.
명령 이름: `CompleteStep` = 수행 서명(T-SG02의 `SignPerformed`), `VerifyStep` = 확인 서명.

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 IssueBatch | 첫 단계 READY, 나머지 PENDING | — | (`BatchIssued`) | (`batch.batch.issued`에 포함) | — |
| PENDING | 직전 단계 COMPLETED (같은 tx) | READY | — | — | (직전 단계 `batch.step.completed`에 포함) | — |
| READY | 🟦 StartStep (OPERATOR) | IN_PROGRESS | 05 §5 착수 게이트 1~9 전부: 순서, 보류 아님, 설비 class·청소·유효기간·정비, 보관 시간, 라인 클리어런스(포장), 설비 예약, 배치당 IN_PROGRESS 1개 | `StepStarted` | `batch.step.started` (+ `equipment.reserved`) | `BT_SEQUENCE_VIOLATION`, `BT_BATCH_ON_HOLD`, `EQ_WRONG_EQUIPMENT_CLASS`, `EQ_NOT_CLEAN`, `EQ_CLEAN_EXPIRED`, `EQ_OUT_OF_SERVICE`, `HT_HOLD_TIME_EXCEEDED`, `EQ_LINE_CLEARANCE_MISSING`, `EQ_IN_USE_BY_OTHER_BATCH`, `BT_CONCURRENT_MODIFICATION` |
| IN_PROGRESS | 🟦 SaveRecords (OPERATOR) | IN_PROGRESS | — (보류 중에도 허용) | — | `batch.step.records_saved` | `BT_INVALID_STEP_STATE` |
| IN_PROGRESS | 🟦 CompleteStep + PERFORMED 서명, 확인 불필요 단계 | COMPLETED (다음 단계 READY / 마지막이면 배치 COMPLETED) | 보류 아님, 필수 기록(params·수율) 입력, 칭량 단계면 칭량 완료, 포장이면 포장재 LOT 적합, 재인증 | `StepCompleted` (+`ProcessParameterExcursion` 범위 밖 시, +`PackagingLotProduced`·`PackagingMaterialConsumed` 포장 시, +`BatchCompleted` 마지막 시) | `batch.step.completed` | `BT_BATCH_ON_HOLD`, `BT_RECORDS_INCOMPLETE`, `DP_DISPENSE_INCOMPLETE`, `MT_LOT_NOT_ELIGIBLE`, `SG_REAUTH_FAILED` |
| IN_PROGRESS (수행 서명 없음) | 🟦 CompleteStep + PERFORMED 서명, 확인 필요 단계 | IN_PROGRESS (`performed_sig_id` 기록) | 위와 같음 | — | `batch.step.performed_signed` | 위와 같음 |
| IN_PROGRESS (수행 서명 있음) | 🟦 VerifyStep + VERIFIED 서명 (VERIFIER/QA) | COMPLETED | 보류 아님, 확인자 ≠ 수행자, 기록 해시 = 수행 서명 시점 해시, 재인증 | 위 CompleteStep과 같음 | `batch.step.verified`, `batch.step.completed` | `BT_BATCH_ON_HOLD`, `SG_SAME_PERSON`, `SG_TARGET_CHANGED`, `SG_REAUTH_FAILED` |
| IN_PROGRESS (수행 서명 있음) | 🟦 SaveRecords | IN_PROGRESS (수행 서명은 남지만 해시 불일치 → 확인 시 `SG_TARGET_CHANGED`, 수행자가 다시 서명) | — | — | `batch.step.records_saved` | — |
| IN_PROGRESS (수행 서명 있음) | 🟦 CompleteStep (다시 수행 서명) | IN_PROGRESS (`performed_sig_id` 교체) | 위 CompleteStep 가드 | — | `batch.step.performed_signed` | 위와 같음 |

**금지 전이**

| 현재 | 시도 | 결과 |
|---|---|---|
| PENDING | StartStep | `BT_SEQUENCE_VIOLATION` (시나리오 ④) |
| IN_PROGRESS, COMPLETED | StartStep | `BT_INVALID_STEP_STATE` |
| PENDING, READY, COMPLETED | SaveRecords·CompleteStep·VerifyStep | `BT_INVALID_STEP_STATE` |
| IN_PROGRESS (수행 서명 없음) | VerifyStep | `BT_INVALID_STEP_STATE` |
| IN_PROGRESS (확인 불필요 단계) | VerifyStep | `BT_INVALID_STEP_STATE` |
| 다른 단계가 IN_PROGRESS | StartStep | `BT_INVALID_STEP_STATE` (D03: 병렬 단계 없음) |
| 동시 착수 2건 | 늦은 쪽 | `BT_CONCURRENT_MODIFICATION` (INV-BT-12) |
| COMPLETED | 되돌리기 | 명령 없음(정정은 기록 정정 + 사유, 상태는 그대로) |

---

## 3. Deviation (DV) — `OPEN → UNDER_INVESTIGATION → PENDING_APPROVAL → CLOSED`

```mermaid
stateDiagram-v2
    [*] --> OPEN: RaiseDeviation / 🟧 IPC·HT·PP 이탈
    OPEN --> UNDER_INVESTIGATION: StartInvestigation
    UNDER_INVESTIGATION --> PENDING_APPROVAL: Submit
    PENDING_APPROVAL --> UNDER_INVESTIGATION: Return(반려, 사유)
    PENDING_APPROVAL --> CLOSED: Close(APPROVED)
    CLOSED --> [*]
```

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 RaiseDeviation (OPERATOR 이상, 심각도 선택) | OPEN | 배치 ID·제목·설명 | `DeviationRaised` (+`BatchHoldRequested` MAJOR 이상) | `deviation.raised` | `PL_VALIDATION_FAILED` |
| — | 🟧 `IpcExcursionDetected` / `HoldTimeExceeded` / `ProcessParameterExcursion` | OPEN (심각도 기본 매핑) | `source_key` 유일 (있으면 no-op) | 위와 같음 | `deviation.raised` (system) | — |
| OPEN | 🟦 StartInvestigation (QA, 담당자 지정) | UNDER_INVESTIGATION | — | `DeviationInvestigationStarted` | `deviation.investigation_started` | `DV_INVALID_STATE` |
| UNDER_INVESTIGATION | 🟦 SaveInvestigation (담당자) | UNDER_INVESTIGATION | 요청자 = 담당자 | — | `deviation.investigation_updated` | `DV_NOT_ASSIGNEE` |
| UNDER_INVESTIGATION | 🟦 Submit (담당자) | PENDING_APPROVAL | 근본 원인, 영향 평가, CAPA ≥ 1 또는 "불필요 + 근거" | — | `deviation.submitted` | `DV_INVESTIGATION_INCOMPLETE`, `DV_NOT_ASSIGNEE` |
| PENDING_APPROVAL | 🟦 Return (QA, 사유) | UNDER_INVESTIGATION | 사유 | — | `deviation.returned` | `AU_REASON_REQUIRED` |
| PENDING_APPROVAL | 🟦 Close (QA, APPROVED 서명) | CLOSED | 서명자 ≠ 담당자, 재인증 | `DeviationClosed` (+`BatchHoldReleaseRequested` 보류가 남아 있으면) | `deviation.closed` | `DV_SELF_APPROVAL`, `SG_REAUTH_FAILED` |
| OPEN·UNDER_INVESTIGATION·PENDING_APPROVAL | 🟦 RequestHoldRelease (QA, 사유 + APPROVED 서명) | 상태 그대로 (`hold_release_requested=true`) | 이 일탈이 보류를 요청했고 아직 해제 요청 안 함 | `BatchHoldReleaseRequested` | `deviation.hold_release_requested` | `DV_NO_ACTIVE_HOLD`, `AU_REASON_REQUIRED` |

**금지 전이**: CLOSED에서 모든 명령 → `DV_INVALID_STATE` · OPEN → PENDING_APPROVAL·CLOSED 직행 → `DV_INVALID_STATE` · 심각도 변경(MVP 없음 — 잘못 분류는 새 일탈 + 사유) · 일탈 삭제(명령 없음).

---

## 4. RecipeVersion (RC) — `DRAFT → IN_REVIEW → APPROVED → EFFECTIVE → SUPERSEDED | RETIRED`

```mermaid
stateDiagram-v2
    [*] --> DRAFT: CreateVersion / Clone
    DRAFT --> IN_REVIEW: Submit
    IN_REVIEW --> DRAFT: Reject(사유)
    IN_REVIEW --> APPROVED: Approve(APPROVED 서명)
    APPROVED --> EFFECTIVE: MakeEffective
    EFFECTIVE --> SUPERSEDED: 새 버전 EFFECTIVE(같은 tx)
    APPROVED --> RETIRED: Retire
    EFFECTIVE --> RETIRED: Retire
    SUPERSEDED --> [*]
    RETIRED --> [*]
```

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 CreateVersion / CloneVersion (ADMIN) | DRAFT | 번호 = 최대 + 1 (동시 생성 하나만) | — | `recipe.version.created` / `recipe.version.cloned` | `RC_VERSION_CONFLICT` |
| DRAFT | 🟦 UpdateVersion (ADMIN, If-Match) | DRAFT | INV-RC-1, -3, -4, -5 | — | `recipe.version.updated` | `RC_INVALID_STEP_ORDER`, `RC_INVALID_SPEC`, `RC_INVALID_HOLD_RULE`, `RC_VERSION_CONFLICT` |
| DRAFT | 🟦 Submit (ADMIN) | IN_REVIEW | 전체 검증 통과 | — | `recipe.version.submitted` | `RC_INVALID_STATE`, `RC_INVALID_*` |
| IN_REVIEW | 🟦 Reject (QA, 사유) | DRAFT | 사유 | — | `recipe.version.rejected` | `AU_REASON_REQUIRED` |
| IN_REVIEW | 🟦 Approve (QA, APPROVED 서명) | APPROVED | 승인자 ≠ 작성자·마지막 수정자, 재인증 | `RecipeVersionApproved` | `recipe.version.approved` | `RC_SELF_APPROVAL`, `SG_REAUTH_FAILED` |
| APPROVED | 🟦 MakeEffective (QA) | EFFECTIVE (이전 EFFECTIVE → SUPERSEDED, 같은 tx) | — | `RecipeVersionMadeEffective` | `recipe.version.made_effective` (+ 이전 버전 `recipe.version.superseded`) | `RC_NOT_APPROVED` |
| APPROVED·EFFECTIVE | 🟦 Retire (QA, 사유) | RETIRED | 사유 | — | `recipe.version.retired` | `AU_REASON_REQUIRED` |

**금지 전이**: DRAFT 외 UpdateVersion → `RC_NOT_DRAFT` (T-RC01: 409 + BLOCKED) · APPROVED 이후 DRAFT로 되돌리기 → 명령 없음(새 버전 Clone) · SUPERSEDED·RETIRED에서 모든 명령 → `RC_INVALID_STATE` · 이미 생성된 배치는 어떤 전이에도 영향 없음(INV-RC-10).
EFFECTIVE를 RETIRE하면 그 제품은 EFFECTIVE 없음 → 이후 CreateBatch는 `BT_NO_EFFECTIVE_RECIPE`.

---

## 5. MaterialLot (MT) — `QUARANTINE → RELEASED → CONSUMED`, `→ REJECTED`

```mermaid
stateDiagram-v2
    [*] --> QUARANTINE: ReceiveLot
    QUARANTINE --> RELEASED: Release(QA)
    QUARANTINE --> REJECTED: Reject(QA)
    RELEASED --> REJECTED: Reject(QA)
    RELEASED --> CONSUMED: 🟧 소비로 수량 0
    REJECTED --> [*]
    CONSUMED --> [*]
```

D04 결정 3: **`EXPIRED`는 저장 상태가 아니다.** 재시험일·사용기한 경과는 `LotEligibility` 조회 시 계산(`RETEST_DATE_PASSED`, `EXPIRED` 사유 코드).

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 ReceiveLot (ADMIN) | QUARANTINE | 필수 입고 항목(INV-MT-6), LOT 번호 유일 | — | `material.lot.received` | `MT_RECEIPT_INCOMPLETE`, `MT_LOT_EXISTS` |
| QUARANTINE | 🟦 Release (QA) | RELEASED | — | `MaterialLotReleased` | `material.lot.released` | `MT_INVALID_STATE` |
| QUARANTINE·RELEASED | 🟦 Reject (QA, 사유) | REJECTED | 사유 | `MaterialLotRejected` | `material.lot.rejected` | `MT_INVALID_STATE`, `AU_REASON_REQUIRED` |
| RELEASED | 🟦 UpdateRetest (QA, 새 재시험일, 사유) | RELEASED | 새 재시험일 ≤ 사용기한 | — | `material.lot.retest_updated` | `MT_RETEST_AFTER_EXPIRY`, `AU_REASON_REQUIRED` |
| RELEASED | 🟧 `MaterialConsumed` / `PackagingMaterialConsumed` (남은 수량 > 0) | RELEASED | 차감 후 ≥ 0 | — | `material.lot.consumed` (system) | (음수 → dead-letter + 경고) |
| RELEASED | 🟧 위와 같음 (남은 수량 = 0) | CONSUMED | 위와 같음 | — | `material.lot.consumed` | 위와 같음 |

**금지 전이**: REJECTED·CONSUMED에서 모든 명령 → `MT_INVALID_STATE` · RELEASED → QUARANTINE 되돌리기 없음 · QUARANTINE·REJECTED LOT 소비 이벤트 → 처리 실패 dead-letter(정상이라면 `LotEligibility`가 먼저 막음).

---

## 6. Equipment (EQ) — 청소 상태 축 + 정비 축

```mermaid
stateDiagram-v2
    [*] --> DIRTY: 등록
    DIRTY --> CLEAN: RecordCleaning(2인)
    CLEAN --> CLEAN: RecordCleaning(재청소)
    CLEAN --> IN_USE: Reserve(BT 착수 tx)
    IN_USE --> DIRTY: 🟧 StepCompleted
```

### 6-1. 청소 상태 (`cleaning_state`)

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 RegisterEquipment (ADMIN) | DIRTY (ACTIVE) | 코드 유일, class 존재 | — | `equipment.equipment.registered` | `EQ_CODE_EXISTS` |
| DIRTY·CLEAN | 🟦 RecordCleaning (OPERATOR 수행 + VERIFIER 확인 서명) | CLEAN (`cleaned_at`, `clean_expires_at = cleaned_at + CEHT`, `dirty_hold_exceeded`는 기록으로 유지) | 확인자 ≠ 수행자, 재인증 | — | `equipment.cleaning.recorded` | `EQ_SAME_PERSON_VERIFY`, `SG_REAUTH_FAILED` |
| CLEAN | 🟦 Reserve (BT 착수 tx 안, 호출자 tx) | IN_USE (`in_use_batch_id`, `in_use_step_id`) | ACTIVE, `now < clean_expires_at`, 예약 없음 (조건부 UPDATE) | — (BT가 `StepStarted`) | `equipment.reserved` | `EQ_NOT_CLEAN`, `EQ_CLEAN_EXPIRED`, `EQ_OUT_OF_SERVICE`, `EQ_IN_USE_BY_OTHER_BATCH` |
| IN_USE | 🟧 `StepCompleted` (같은 step_id) | DIRTY (`dirty_since` = 완료 시각, 예약 해제) | `in_use_step_id` = 이벤트 step_id (다르면 no-op + 경고) | — | `equipment.released` (system) | — |
| DIRTY | ⏱ 스케줄러: `now ≥ dirty_since + DEHT` ∧ 플래그 없음 | DIRTY (`dirty_hold_exceeded = true`) | 1회 | `DirtyHoldExceeded` (last_batch_id 포함 → RV 예외) | `equipment.dirty_hold_exceeded` (system) | — |

### 6-2. 정비 상태 (`service_state`)

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| ACTIVE | 🟦 SetOutOfService (ADMIN, 사유) | OUT_OF_SERVICE | `cleaning_state ≠ IN_USE` | — | `equipment.status.changed` | `EQ_INVALID_STATE`, `AU_REASON_REQUIRED` |
| OUT_OF_SERVICE | 🟦 SetActive (ADMIN, 사유) | ACTIVE + `cleaning_state = DIRTY` (`dirty_since = now`) | 사유 | — | `equipment.status.changed` | `AU_REASON_REQUIRED` |

정비 후 복귀하면 **반드시 DIRTY** — 정비 작업이 청소 상태를 보장하지 않으므로 재청소를 강제한다.

**금지 전이**: IN_USE에서 RecordCleaning·SetOutOfService → `EQ_INVALID_STATE` · DIRTY에서 Reserve → `EQ_NOT_CLEAN` · 다른 단계가 예약한 설비 Reserve → `EQ_IN_USE_BY_OTHER_BATCH`.

### 6-3. 작업실(Room)
- 저장 상태는 `CLEAN`·`DIRTY`만. 청소 기록 규칙은 6-1과 같음(CEHT·DEHT 동일 적용).
- `IN_USE`는 **계산 표시**: 소속 설비 중 하나라도 IN_USE면 IN_USE(REQ-EQ-001 표시 요구 충족).
- 소속 설비의 `StepCompleted` 처리 시 실도 DIRTY (같은 이벤트 처리 tx).
- 설비 사용 가능 판정에 소속 실 상태 포함(INV-EQ-6) — 실이 DIRTY·만료면 `EQ_NOT_CLEAN`/`EQ_CLEAN_EXPIRED`(사유에 `room_id`).

---

## 7. HoldClock (HT) — `RUNNING → STOPPED`, `→ EXCEPTION_APPROVED → STOPPED`

```mermaid
stateDiagram-v2
    [*] --> RUNNING: 🟧 StepCompleted(from)
    RUNNING --> RUNNING: ⏱ 경고·초과 1회 기록
    RUNNING --> EXCEPTION_APPROVED: ApproveException(초과 후)
    RUNNING --> STOPPED: 🟧 StepStarted(to)
    EXCEPTION_APPROVED --> STOPPED: 🟧 StepStarted(to)
    STOPPED --> [*]
```

화면 표시 상태(계산): `RUNNING` + now < warn_at → **정상**, warn_at ≤ now < deadline → **WARNING**, now ≥ deadline → **EXCEEDED**.

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟧 `StepCompleted` (스냅샷 보관 규칙의 from_step) | RUNNING (`deadline`, `warn_at` 계산) | 같은 (배치, 규칙) 시계 없음 (있으면 no-op) | — | `holdtime.clock.started` (system) | — |
| RUNNING | ⏱ now ≥ warn_at ∧ `warned_at` 없음 | RUNNING (`warned_at`) | 1회 | `HoldTimeWarning` | `holdtime.clock.warned` (system) | — |
| RUNNING | ⏱ now ≥ deadline ∧ `exceeded_at` 없음 | RUNNING (`exceeded_at`) | 1회 | `HoldTimeExceeded` | `holdtime.clock.exceeded` (system) | — |
| RUNNING | 🟦 ApproveException (QA, APPROVED 서명, 사유, 일탈 ID) | EXCEPTION_APPROVED | now ≥ deadline, 일탈 ID 있음, 재인증 | `HoldTimeExceptionApproved` | `holdtime.clock.exception_approved` | `HT_NOT_EXCEEDED`, `HT_DEVIATION_REQUIRED`, `AU_REASON_REQUIRED`, `SG_REAUTH_FAILED` |
| RUNNING·EXCEPTION_APPROVED | 🟧 `StepStarted` (to_step) | STOPPED (`stopped_at`, 초과 여부 확정) | — | — | `holdtime.clock.stopped` (system) | — |

**금지 전이**: STOPPED에서 모든 명령 → `HT_INVALID_STATE` · EXCEPTION_APPROVED에서 ApproveException → `HT_INVALID_STATE` · 초과 전 ApproveException → `HT_NOT_EXCEEDED`.
착수 게이트(INV-HT-3): `RUNNING` ∧ now ≥ deadline → `HT_HOLD_TIME_EXCEEDED`. `EXCEPTION_APPROVED`면 통과.
스케줄러가 늦어 `exceeded_at`이 없는 채로 `StepStarted`가 와도(게이트는 계산이라 정상이면 이미 차단됨) 정지 시 `stopped_at > deadline`이면 `HoldTimeExceeded`를 그때 1회 발행한다.

---

## 8. BatchReview (RV) — `IN_REVIEW → RELEASED | REJECTED`

```mermaid
stateDiagram-v2
    [*] --> IN_REVIEW: StartReview
    IN_REVIEW --> IN_REVIEW: Acknowledge / 새 예외 반영
    IN_REVIEW --> RELEASED: ApproveRelease(APPROVED)
    IN_REVIEW --> REJECTED: RejectRelease(APPROVED + 사유)
    RELEASED --> [*]
    REJECTED --> [*]
```

`NOT_STARTED`는 저장하지 않는다(검토 행 없음 = 시작 전).

| 현재 | 명령 / 이벤트 | 다음 | 가드 | 발행 이벤트 | 감사 action | 에러 코드 |
|---|---|---|---|---|---|---|
| — | 🟦 StartReview (QA) | IN_REVIEW (예외 목록 스냅샷 + `VerifyAll` 결과 반영) | BT `BatchState = COMPLETED`, 같은 배치 검토 없음 | `ReviewStarted` | `review.started` | `RV_BATCH_NOT_COMPLETED`, `RV_INVALID_STATE` |
| IN_REVIEW | 🟦 AcknowledgeItem (QA, 코멘트) | IN_REVIEW | 항목 미확인 | — | `review.item.acknowledged` | `RV_INVALID_STATE` |
| IN_REVIEW | 🟧 새 예외(읽기 모델 갱신) | IN_REVIEW (미확인 항목 추가) | — | — | 없음 — 프로젝션 갱신이라 감사 대상 아님(원 사건은 발생 컨텍스트가 이미 감사) | — |
| IN_REVIEW | 🟦 ApproveRelease (QA, APPROVED 서명 "출하 승인") | RELEASED | 미종결 일탈 0(DV 직접 조회), 미확인 예외 0, 보류 아님, 서명 검증 실패 0, 결정자 독립 — 모두 평가 | `BatchReleased` | `review.decided` | `RV_OPEN_DEVIATION_EXISTS`, `RV_UNACKNOWLEDGED_EXCEPTIONS`, `RV_BATCH_ON_HOLD`, `RV_SIGNATURE_INVALID`, `RV_NOT_INDEPENDENT`, `SG_REAUTH_FAILED` (차단 감사 `review.decision.BLOCKED`) |
| IN_REVIEW | 🟦 RejectRelease (QA, APPROVED 서명 "출하 거부", 사유) | REJECTED | 결정자 독립, 사유 (미종결 일탈·보류는 거부를 막지 않음) | `BatchRejected` | `review.decided` | `RV_NOT_INDEPENDENT`, `AU_REASON_REQUIRED`, `SG_REAUTH_FAILED` |

**금지 전이**: RELEASED·REJECTED에서 모든 명령 → `RV_INVALID_STATE` (번복 없음 — INV-RV-9) · 같은 배치 두 번째 StartReview → `RV_INVALID_STATE`.

---

## 9. 부록 — 작은 상태 기계

| 대상 | 상태 | 전이 | 비고 |
|---|---|---|---|
| DispenseOrder (DP) | `OPEN → IN_PROGRESS → COMPLETED`, `OPEN → CANCELLED` | 첫 칭량 확정 → IN_PROGRESS, 합계가 오차 안 → COMPLETED(`dispensing.order.completed`), 🟧 `BatchCancelled` → CANCELLED | COMPLETED·CANCELLED 지시에 칭량 → `DP_INVALID_STATE` |
| IpcSeries (QC) | 저장 상태 없음 (`consecutive_fail`, `excursion_seq` 카운터) | FAIL → +1, 한도 도달 시 `IpcExcursionDetected` 1회, PASS → 0 | 단계 IN_PROGRESS 아님 → `QC_STEP_NOT_IN_PROGRESS` |
| User (ID) | `ACTIVE ↔ DISABLED`(되돌리기 MVP 없음) | Disable(ADMIN, 사유) | 잠금은 상태 아님(`locked_until` 계산) |
| Session (ID) | 저장 상태 없음 (`revoked_at`, `last_seen_at`) | 로그아웃 → revoked | 유휴 만료는 계산 |

---

## 10. D04에서 바뀐 것 (→ 다른 문서 반영)

| # | 내용 | 반영 |
|---|---|---|
| 1 | Step에 확인 대기 상태 없음 — `IN_PROGRESS` + `performed_sig_id` (결정 2) | T-SG02 INV-SG-7 |
| 2 | MaterialLot `EXPIRED` 저장 상태 삭제, 상태 = QUARANTINE·RELEASED·REJECTED·CONSUMED (결정 3) | T-MT01, 용어집 #19, 05 §2.7 |
| 3 | HoldClock 저장 상태 = RUNNING·STOPPED·EXCEPTION_APPROVED, WARNING·EXCEEDED는 계산 (결정 3) | D04 초안 |
| 4 | 종결 배치에도 보류 요청 수용 + `post_decision_hold` 경고 (결정 4) | 05 §4 |
| 5 | BatchReview `NOT_STARTED` 없음 | D04 초안 |
| 6 | 정비 복귀 시 설비 DIRTY 강제, 실 IN_USE는 계산 표시 | T-EQ01 |
| 7 | 이벤트 추가: `BatchCancelled`(BT → DP·RV), `DirtyHoldExceeded`(EQ → RV) | 04 §4, C02 §5 |
| 8 | Deviation 상태 이름 `UNDER_INVESTIGATION`, 반려 action `deviation.returned` | 05 §2.12 |
| 9 | 작업지시 발행 API `/release-to-floor` → `/issue` | T-BT01 |
| 10 | 새 에러 코드: `ID_UNAUTHENTICATED`, `ID_FORBIDDEN`, `SG_ROLE_NOT_ALLOWED`, `MT_LOT_NOT_ELIGIBLE`, `MT_RECEIPT_INCOMPLETE`, `MT_RETEST_AFTER_EXPIRY`, `QC_VALUE_OUT_OF_PHYSICAL_RANGE`, `EQ_INVALID_STATE`, `EQ_CODE_EXISTS`, `HT_INVALID_STATE`, `DV_NOT_ASSIGNEE`, `DP_INVALID_STATE`, `PL_BAD_REQUEST`, `PL_VALIDATION_FAILED`, `PL_NOT_FOUND`, `PL_INTERNAL` (HTTP 16개) + LS 결과 코드 `LS_UNKNOWN_EVENT_TYPE` | 07 |
