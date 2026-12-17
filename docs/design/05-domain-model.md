# 05 — 도메인 모델 (애그리거트 · 불변식 · 이벤트 · 정책)

| 항목 | 내용 |
|---|---|
| 목적 | 컨텍스트별 애그리거트·불변식·트랜잭션 경계·이벤트·포트를 확정. 구현 작업(T-*)의 불변식 원본 |
| 작업 | D03 · 브랜치 `docs/D03-domain-model` |
| 근거 | C02 초안, C05 시나리오 ①~⑦, `docs/design/01~03`, `docs/srs/SRS.md`, 작업 문서 T-* §불변식 |
| 연관 | `04-context-map.md`(경계·이벤트 카탈로그·포트·결정 기록), D04 상태 기계, D05 ERD |
| 상태 | v1 동결(D08, 2026-12-17) — 이후 변경 규칙은 `10-design-review.md` §4 |

> 불변식 번호는 작업 문서의 번호를 그대로 쓴다(시험 이름·추적표와 연결). 이 문서에서 새로 만든 불변식은 🆕, 문구를 바꾼 것은 ✎. 작업 문서가 이 문서와 다르면 이 문서가 기준이고, 작업 문서는 D03에서 함께 고쳤다(§8).

---

## 1. 이벤트 스토밍 (시나리오 ①~⑦)

범례: 🟦 명령 · 🟨 애그리거트 · 🟧 이벤트 · 🟪 정책("~하면 ~한다") · ⛔ 차단(BLOCKED 감사)

### ① 재시험일이 지난 부형제 — 칭량 스캔 차단

| # | 🟦 명령 (행위자) | 🟨 애그리거트 | 🟧 이벤트 / ⛔ 결과 | 🟪 정책 |
|---|---|---|---|---|
| 1 | CreateBatch (작업 지시자) | BT `Batch` | 🟧 `BatchCreated` | 🟪 배치가 생성되면 → DP가 원료 지시마다 `DispenseOrder` 생성 (P-01) |
| 2 | IssueBatch | BT `Batch` | 🟧 `BatchIssued` | — |
| 3 | ScanLot(lotNo) (작업자) | DP `DispenseOrder` → MT `LotEligibility.Check`(조회) | ⛔ `DP_LOT_NOT_ELIGIBLE`(`RETEST_DATE_PASSED`) + 대체 LOT 후보 FEFO 3개, 감사 `dispensing.scan.BLOCKED` | — |
| 4 | ScanLot(대체 LOT) → RecordWeighing | DP `DispenseOrder` | 🟧 `MaterialConsumed` → 지시 모두 완료 시 🟧 `DispenseCompleted` | 🟪 원료가 소비되면 → MT 수량 차감(P-07), GN 링크(P-06) |

### ② 과립 후 보관 시간 경고·초과 → QA 예외 승인 후 타정

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | CompleteStep(최종 혼합) | BT `Batch` | 🟧 `StepCompleted` | 🟪 단계가 완료되면 → HT가 보관 시계 시작(H3) (P-02) |
| 2 | (시간 경과 — 스케줄러) | HT `HoldClock` | 🟧 `HoldTimeWarning`(80%) | 🟪 경고 시각이 지나면 → 경고 1회 발행 (P-04) |
| 3 | (시간 경과) | HT `HoldClock` | 🟧 `HoldTimeExceeded` | 🟪 보관 시간이 초과되면 → DV가 일탈 생성(MAJOR) (P-10) → 🟧 `DeviationRaised`, 🟧 `BatchHoldRequested` |
| 4 | StartStep(타정) | BT `Batch` + `StartGate` | ⛔ `HT_HOLD_TIME_EXCEEDED` (+ 보류 처리 후엔 `BT_BATCH_ON_HOLD`도 함께 반환 — INV-BT-11) | 🟪 보류 요청이 오면 → BT 보류 (P-12) |
| 5 | ApproveHoldTimeException (QA, APPROVED 서명, 일탈 ID) | HT `HoldClock` | 🟧 `HoldTimeExceptionApproved` | — |
| 6 | RequestHoldRelease (QA, APPROVED 서명) | DV `Deviation` | 🟧 `BatchHoldReleaseRequested` | 🟪 해제 요청이 오면 → BT 보류 사유 해제 (P-13) → 🟧 `BatchHoldReleased` |
| 7 | StartStep(타정) | BT `Batch` | 🟧 `StepStarted` | 🟪 다음 단계가 착수되면 → HT 시계 정지 (P-03) |

### ③ 타정 중 정제 무게 연속 이탈 → 자동 일탈·보류·검토 표시

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | RecordIpcResult ×3 (FAIL) | QC `IpcSeries` (BT `StepState`·`IpcSpecs` 조회) | 🟧 `IpcResultRecorded` ×3, 3번째에 🟧 `IpcExcursionDetected` (구간 1회) | 🟪 IPC가 연속 3회 이탈하면 → DV 일탈 생성 (P-09) |
| 2 | (정책) RaiseDeviation | DV `Deviation` (`source_key` 유일) | 🟧 `DeviationRaised`(MAJOR) + 🟧 `BatchHoldRequested` (같은 tx) | 🟪 중대 일탈이 생기면 → BT 보류 (P-12) |
| 3 | (정책) PlaceHold | BT `Batch` | 🟧 `BatchHeld` | — |
| 4 | StartStep(코팅) | BT `Batch` | ⛔ `BT_BATCH_ON_HOLD` | — |
| 5 | (읽기 모델) | RV 프로젝션 | 예외 목록에 일탈 1건(중복 없음) | 🟪 모든 이벤트·BLOCKED 감사 → RV 읽기 모델 (P-16) |

### ④ 단계 건너뛰기

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | StartStep(과립) — 혼합 미완료 | BT `Batch` | ⛔ `BT_SEQUENCE_VIOLATION`, 상태 불변, 감사 `batch.step.start.BLOCKED` | — |

### ⑤ 청소 유효기간이 지난 설비

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | StartStep(혼합, 혼합기 M-01) | BT `Batch` → EQ `EquipmentReadiness.Check` | ⛔ `EQ_CLEAN_EXPIRED` (now ≥ cleaned_at + CEHT) | — |
| 2 | RecordCleaning(수행자) → VerifyCleaning(확인자 ≠ 수행자) | EQ `Equipment` | 상태 `CLEAN`, `clean_expires_at` 갱신 | — |
| 3 | StartStep(혼합) | BT `Batch` + EQ `EquipmentReservation.Reserve`(같은 tx) | 🟧 `StepStarted`, 설비 `IN_USE` | 🟪 단계가 완료되면 → EQ 설비 `DIRTY`, 예약 해제 (P-05) |

### ⑥ 미종결 일탈이 있는 배치의 출하 승인 시도

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | StartReview (QA) — BT `BatchState=COMPLETED` 조회 | RV `BatchReview` | 🟧 `ReviewStarted` | 🟪 검토가 시작되면 → BT 배치 `UNDER_REVIEW` (P-14) |
| 2 | AcknowledgeException ×n (QA) | RV `BatchReview` | 감사 `review.exception.acknowledged` | — |
| 3 | ApproveRelease (QA) | RV `BatchReview` → DV `OpenByBatch`(FOR SHARE), BT `HoldState` | ⛔ `RV_OPEN_DEVIATION_EXISTS` | — |
| 4 | CloseDeviation (QA ≠ 조사 담당) | DV `Deviation` | 🟧 `DeviationClosed` (+보류 남아 있으면 `BatchHoldReleaseRequested`) | P-13 |
| 5 | ApproveRelease (QA, APPROVED 서명) | RV `BatchReview` | 🟧 `BatchReleased` | 🟪 출하가 결정되면 → BT 배치 `RELEASED` (P-15), GN 표시 |

### ⑦ 감사 기록 직접 수정 후 검증

| # | 🟦 명령 | 🟨 애그리거트 | 🟧 이벤트 / ⛔ | 🟪 정책 |
|---|---|---|---|---|
| 1 | (앱 역할) `UPDATE audit.audit_entry` | AU `AuditEntry` | ⛔ 권한 없음 + 트리거 예외 (INV-AU-1, -8) | — |
| 2 | (superuser) 트리거 끄고 1행 수정 | — | — | — |
| 3 | VerifyChain | AU (조회) | 결과 `MODIFIED` at seq=k (첫 불일치) | — |

> 7개 시나리오 모두 §4 정책과 §2 포트만으로 설명된다. 교차 쓰기가 필요한 단계 없음(§7).

---

## 2. 컨텍스트별 모델

### 2.1 PL 플랫폼 — 애그리거트 없음

책임: tx 실행기, outbox/inbox, 멱등성 키, Clock, 에러 모델. 업무 규칙 없음.

| ID | 불변식 | REQ |
|---|---|---|
| INV-PL-1 | 같은 `Idempotency-Key`+사용자+본문 → 처음 응답 재생, 본문 다르면 `PL_IDEMPOTENCY_KEY_REUSED`(422) | REQ-BT-006 |
| INV-PL-2 | 이벤트는 업무 변경과 같은 tx로 outbox에 기록 | REQ-BT-008, NFR-DI-002 |
| INV-PL-3 | 구독자는 같은 이벤트를 두 번 받아도 결과 동일(`inbox_dedup`) | REQ-BT-008 |
| INV-PL-4 | 저장되는 모든 시각은 `Clock.Now()`(UTC) | NFR-DI-001 |

제공: `TxRunner`, `Outbox`, `Clock`, `IdempotencyStore` (contract 아님 — `internal/platform`은 모든 컨텍스트가 import 가능한 유일한 공용 패키지).

### 2.2 AU 감사

```mermaid
classDiagram
    class AuditEntry {
      +seq int64
      +occurred_at time
      +actor_id UUID
      +action string
      +entity_type, entity_id
      +before, after json
      +reason string
      +prev_hash, hash bytes
    }
    class ChainCheckpoint { +seq int64  +hash bytes  +exported_at time }
    AuditEntry ..> ChainCheckpoint : 주기적 스냅샷
```

트랜잭션: `AuditWriter.Write`는 **호출자 tx**에 참여(업무 변경과 원자적). 차단 기록만 별도 tx(INV-AU-5).

| ID | 불변식 | REQ |
|---|---|---|
| INV-AU-1 | INSERT만. UPDATE/DELETE는 트리거 예외 | REQ-AU-002 |
| INV-AU-2 | `occurred_at` 서버 시각, `actor_id` 인증 사용자(시스템 작업은 `system` + 원인 이벤트 ID) | REQ-AU-001, NFR-DI-001 |
| INV-AU-3 | `seq` 빈틈 없이 증가, `hash = SHA-256(prev_hash ‖ canonical_json(row))` | REQ-AU-003 |
| INV-AU-4 | 사유 필수 action(수정·예외·수기·취소)은 사유 없으면 `AU_REASON_REQUIRED` | REQ-AU-001, NFR-DI-003 |
| INV-AU-5 | 차단은 업무 tx 롤백 후 별도 tx로 `<ctx>.<action>.BLOCKED` + `blockReasons` | REQ-AU-004 |
| INV-AU-6 | 검증: genesis부터 해시·seq 연속 확인, 첫 불일치 seq와 유형(`MODIFIED`/`GAP`/`REORDERED`) | REQ-AU-003 |
| INV-AU-7 | 체크포인트를 DB와 외부 사본으로 내보냄(전체 재계산 위조 탐지) | REQ-AU-003, NFR-REL-001 |
| INV-AU-8 | `mes_app`은 `audit.*`에 INSERT·SELECT만 + 트리거(이중 방어) | NFR-SEC-003, REQ-AU-002 |
| INV-AU-9 | `signature.signature`, `batch.batch_event`도 같은 권한 규칙 | NFR-SEC-003, NFR-REL-002 |

발행: 없음(감사는 이벤트가 아님). 제공: `AuditWriter`, `AuditQuery`, `ChainVerifier`.

### 2.3 ID 식별인증

```mermaid
classDiagram
    class User { +id UUID  +login_id  +roles Set~Role~  +state ACTIVE|DISABLED  +failed_count  +locked_until }
    class Session { +id  +user_id  +last_seen_at  +revoked_at }
    class Role { <<enumeration>> OPERATOR VERIFIER QA ADMIN }
    User "1" --> "*" Session
    User --> Role
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-ID-1 | 역할 ∈ {OPERATOR, VERIFIER, QA, ADMIN}, 복수 가능 | REQ-ID-001 |
| INV-ID-2 | 5회 연속 실패 → 30분 잠금, 성공 시 초기화 | REQ-ID-002 |
| INV-ID-3 | 세션 유휴 15분 만료, 로그아웃 즉시 폐기 | REQ-ID-002 |
| INV-ID-4 | 사용자 삭제 없음(`DISABLED`), 로그인 ID 재사용 금지 | REQ-ID-004 |
| INV-ID-5 | 재인증 실패도 실패 카운트에 포함 | REQ-ID-003 |
| INV-ID-6 🆕 | 모든 명령은 실행 전 역할 권한 검사, 거부는 `ID_FORBIDDEN` + BLOCKED 감사 | REQ-ID-005, NFR-SEC-001 |
| INV-ID-7 🆕 | 사용자·역할 생성·변경·비활성화는 같은 tx에서 감사 기록(before/after) | REQ-AU-006 |

제공: `Authenticator.Reauthenticate`, `UserDirectory`. 발행 이벤트 없음.

### 2.4 SG 전자서명

```mermaid
classDiagram
    class Signature {
      +id UUID
      +signer_id UUID
      +meaning PERFORMED|VERIFIED|APPROVED
      +display_meaning string
      +target_type, target_id
      +target_hash bytes
      +signed_at time
      +reason string
    }
```

트랜잭션: `Sign`은 **호출자 tx**에 참여(서명과 서명 대상 상태 변경이 원자적).

| ID | 불변식 | REQ |
|---|---|---|
| INV-SG-1 ✎ | 의미 ∈ {PERFORMED, VERIFIED, APPROVED} (3종. 출하 승인·거부 등 화면 문구는 `display_meaning`) | REQ-SG-001 |
| INV-SG-2 | 서명 시 비밀번호 재인증 필수, 실패 시 서명 없음 + 실패 카운트 | REQ-ID-003 |
| INV-SG-3 | 서명은 `target_type+target_id+target_hash`(canonical_json SHA-256)에 묶임 | REQ-SG-001, REQ-SG-004 |
| INV-SG-4 | 서명 수정·삭제 불가 | REQ-AU-002, NFR-SEC-003 |
| INV-SG-5 | APPROVED는 QA만, VERIFIED는 VERIFIER/QA, PERFORMED는 OPERATOR 이상. ADMIN 단독 역할은 업무 서명 불가 | REQ-SG-001, NFR-SEC-002 |
| INV-SG-6 | VERIFIED 서명자 ≠ 같은 대상 PERFORMED 서명자 — `SG_SAME_PERSON` | REQ-SG-002 |
| INV-SG-7 (소유: BT) | 확인 필요 단계 완료 = PERFORMED + VERIFIED 둘 다 | REQ-SG-002 |
| INV-SG-8 | 확인 서명 대상 해시 = 수행 서명 시점 스냅샷, 다르면 `SG_TARGET_CHANGED` | REQ-SG-004 |
| INV-SG-9 | 현재 해시 ≠ 서명 해시 → "서명 후 변경됨" 표시(검토 예외) | REQ-SG-004, REQ-SG-003 |

제공: `SignatureService.Sign`, `VerifyAll`. 발행 이벤트 없음(서명은 각 업무 이벤트의 `signature_id`로 전달).

### 2.5 RC 레시피

```mermaid
classDiagram
    class MasterRecipe { +id  +product_code  +name }
    class RecipeVersion {
      +version int
      +state DRAFT|IN_REVIEW|APPROVED|EFFECTIVE|SUPERSEDED|RETIRED
      +author_id  +approved_signature_id
    }
    class RecipeStep { +seq  +step_code  +unit_procedure  +equipment_class  +requires_verification }
    class MaterialInstruction { +step_code  +material_code  +qty  +uom  +tolerance_pct }
    class IpcSpec { +step_code  +test_code  +lsl  +usl  +consecutive_limit }
    class HoldTimeRule { +from_step  +to_step  +max_minutes  +warn_pct }
    class ProcessParam { +step_code  +param_code  +min  +max  +uom }
    MasterRecipe "1" *-- "*" RecipeVersion
    RecipeVersion "1" *-- "*" RecipeStep
    RecipeVersion "1" *-- "*" MaterialInstruction
    RecipeVersion "1" *-- "*" IpcSpec
    RecipeVersion "1" *-- "*" HoldTimeRule
    RecipeVersion "1" *-- "*" ProcessParam
```

트랜잭션: 루트 `MasterRecipe`(결정 5) — 유효화 시 새 버전 EFFECTIVE + 이전 SUPERSEDED가 한 애그리거트 한 tx.

| ID | 불변식 | REQ |
|---|---|---|
| INV-RC-1 | 버전 = 단계(seq 1..n 연속, step_code 유일) + 원료 지시 + IPC 규격 + 보관 규칙 + 공정 파라미터 | REQ-RC-001 |
| INV-RC-2 | DRAFT만 수정, IN_REVIEW 이후 읽기 전용 | REQ-RC-002 |
| INV-RC-3 | 원료 지시 step_code는 칭량 단계, 0 < tol ≤ 10% | REQ-RC-001, REQ-DP-002 |
| INV-RC-4 | IPC `lsl < usl`, 연속 한도 ≥ 1(기본 3) | REQ-RC-001, REQ-QC-002 |
| INV-RC-5 | 보관 규칙 from.seq < to.seq, max > 0, 0 < warn_pct < 100 | REQ-RC-004 |
| INV-RC-6 | 새 버전 번호 = 최대 + 1, 동시 생성 하나만 성공 | REQ-RC-002 |
| INV-RC-7 | 승인자 ≠ 작성자(마지막 수정자 포함) — `RC_SELF_APPROVAL` | REQ-RC-003 |
| INV-RC-8 | 승인 = QA APPROVED 서명, 대상 = 버전 전체 스냅샷 | REQ-RC-003 |
| INV-RC-9 | 제품당 EFFECTIVE ≤ 1, 유효화 시 이전 EFFECTIVE → SUPERSEDED (같은 tx) | REQ-RC-002 |
| INV-RC-10 | 이미 생성된 배치는 영향 없음 | REQ-BT-001 |
| INV-RC-11 🆕 | 원료 지시의 `material_code`·단계의 `equipment_class`는 RC 사본(`material_ref`·`equipment_class_ref`)에 있고 활성이어야 저장·제출 가능 — `RC_UNKNOWN_MATERIAL`, `RC_UNKNOWN_EQUIPMENT_CLASS` (D05 결정 2) | REQ-RC-001 |

발행: `RecipeVersionApproved`, `RecipeVersionMadeEffective`. 구독(D05): `MaterialRegistered/Updated`, `EquipmentClassRegistered/Updated` → 사본 갱신. 제공: `RecipeCatalog`.

### 2.6 BT 배치실행 (핵심)

```mermaid
classDiagram
    class Batch {
      +id  +batch_no
      +state CREATED|ISSUED|IN_PROGRESS|COMPLETED|UNDER_REVIEW|RELEASED|REJECTED|CANCELLED
      +hold_state NONE|ON_HOLD
      +recipe_snapshot RecipeSnapshot
      +planned_qty
      +issued_at, issued_by
      +version int
      +StartStep() +CompleteStep() +PlaceHold() +ReleaseHold()
    }
    class Step {
      +seq  +step_code
      +state PENDING|READY|IN_PROGRESS|COMPLETED
      +started_at, started_by, completed_at, completed_by
      +equipment_id (MVP 단계당 1대)
      +params Map  +yield_actual  +yield_theoretical
      +performed_sig_id  +verified_sig_id
      +version int
    }
    class BatchHold { +deviation_id  +reason  +placed_at  +released_at }
    class PackagingOutput { +packaging_lot_no  +qty }
    class PackagingMaterialUse { +material_lot_id  +qty_count }
    class RecipeSnapshot { <<value object>> }
    Batch "1" *-- "1..*" Step
    Batch "1" *-- "*" BatchHold
    Batch "1" *-- "0..1" PackagingOutput
    Step "1" *-- "*" PackagingMaterialUse
    Batch --> RecipeSnapshot
```

트랜잭션: Batch가 Step을 품는다(순서 불변식이 배치 전체에 걸침). 한 명령 = Batch 1개 + 감사 + (서명) + outbox. **예외 1건**: 착수 시 EQ `EquipmentReservation.Reserve`가 같은 tx에서 EQ 자기 테이블을 조건부 갱신(결정 2, INV-EQ-12) — 두 애그리거트가 한 tx에 들어가지만 각자 자기 코드로 자기 테이블만 바꾸고, 사후 보상보다 단순하고 동시성이 확실해 채택.

| ID | 불변식 | REQ |
|---|---|---|
| INV-BT-1 | 생성 시 EFFECTIVE 버전을 `recipe_snapshot`으로 고정 | REQ-BT-001 |
| INV-BT-2 | 배치 번호 `<제품코드>-<YY>-<4자리>` 제품·연도별 빈틈 없이, 중복 불가 | REQ-BT-002 |
| INV-BT-3 | 단계 seq 1..n 생성, 발행 시 첫 단계만 READY, 나머지 PENDING | REQ-BT-003 |
| INV-BT-4 ✎ | CREATED에서만 취소(사유 필수), `ISSUED` 이후 취소 불가(MVP). 배치는 삭제하지 않음 | NFR-REL-002, REQ-AU-001 |
| INV-BT-5 | 계획 수량 > 0, 원료 지시량은 계획 수량 비례로 스케일해 스냅샷에 저장 | REQ-BT-001 |
| INV-BT-6 | 착수는 READY만, 직전 단계 미완료 → `BT_SEQUENCE_VIOLATION` | REQ-BT-003 |
| INV-BT-7 | `hold_state=ON_HOLD` → 착수·완료 모두 `BT_BATCH_ON_HOLD` | REQ-BT-007 |
| INV-BT-8 | 완료는 IN_PROGRESS + 필수 기록(params) + PERFORMED 서명 | REQ-BT-009, REQ-SG-001 |
| INV-BT-9 | 단계 완료 → 다음 단계 READY(같은 tx), 마지막 단계 완료 → COMPLETED | REQ-BT-003 |
| INV-BT-10 | 공정 파라미터가 범위 밖이면 완료는 되되 `ProcessParameterExcursion` 발행 | REQ-BT-010 |
| INV-BT-11 | 게이트는 모두 평가하고 실패 사유를 전부 반환 | REQ-BT-004 |
| INV-BT-12 | 단계 전이는 조건부 UPDATE(state·version), 0행이면 `BT_CONCURRENT_MODIFICATION`/`BT_INVALID_STEP_STATE` | REQ-BT-005 |
| INV-BT-13 | 배치 저장은 `batch.version` 낙관적 잠금 | REQ-BT-005 |
| INV-BT-14 | 멱등 재요청은 업무 로직 재실행 없음(감사·outbox·batch_event 1건) | REQ-BT-006 |
| INV-BT-15 | `Replay(events) → BatchState` 순수 함수, 모든 상태 변경은 대응 이벤트 | REQ-BT-008 |
| INV-BT-16 | 시작 시 `Replay == Load` 점검, 불일치면 `/readyz` 실패(자동 수정 안 함) | REQ-BT-008 |
| INV-BT-17 | outbox 미발행 이벤트는 재시작 후 전달, inbox로 중복 무해 | REQ-BT-008 |
| INV-BT-18 🆕 | 포장 단계 완료 시 포장 LOT 번호 `<batch_no>-P<n>` 부여, 포장재 LOT(MT `LotEligibility` 통과)·사용 개수 기록 → `PackagingLotProduced`, `PackagingMaterialConsumed` 같은 tx | REQ-BT-011 |
| INV-BT-19 🆕 | 상태 `UNDER_REVIEW`/`RELEASED`/`REJECTED`는 RV 이벤트 정책으로만 전이: `ReviewStarted`(COMPLETED에서만), `BatchReleased`·`BatchRejected`(UNDER_REVIEW에서만). 그 밖 상태면 처리 실패 → dead-letter + 경고. 멱등 | REQ-RV-003, REQ-RV-002 |
| INV-BT-20 🆕 | 단계마다 착수·완료 서버 시각, 수행자, 사용 설비 ID를 기록(필수, 사후 수정 불가) | REQ-BT-009 |
| INV-BT-21 🆕 | 단계 완료 시 실제 수율과 이론 수율(스냅샷)을 함께 기록(MVP는 판정 없음) | REQ-BT-012 |
| INV-DV-4 (소유: BT) | 보류 요청 → `batch_hold` 행 추가 + ON_HOLD, 열린 사유가 남으면 유지, 0이면 NONE. 멱등 | REQ-DV-002, REQ-BT-007 |
| INV-SG-7 (소유: BT) | 확인 필요 단계 완료 = PERFORMED + VERIFIED | REQ-SG-002 |

발행: `BatchCreated`, `BatchIssued`, `StepStarted`, `StepCompleted`, `ProcessParameterExcursion`, `BatchCompleted`, `BatchHeld`, `BatchHoldReleased`, `PackagingLotProduced`, `PackagingMaterialConsumed`.
구독: `BatchHoldRequested`, `BatchHoldReleaseRequested`(DV), `ReviewStarted`, `BatchReleased`, `BatchRejected`(RV).
제공: `StepQuery{StepState, IpcSpecs, HoldState, BatchState}`, `StepCommands`(LS용). 사용: `RecipeCatalog`, `EquipmentReadiness`, `EquipmentReservation`, `HoldTimeGate`, `DispenseQuery`, `LotEligibility`(포장재), `SignatureService`, `AuditWriter`.

### 2.7 MT 원료

```mermaid
classDiagram
    class MaterialLot {
      +id  +lot_no  +material_code
      +state QUARANTINE|RELEASED|REJECTED|CONSUMED
      +retest_date  +expiry_date
      +qty_on_hand  +uom
      +supplier  +manufacturer_lot  +received_at
    }
    class Eligibility { <<value object>> +ok  +reasons  +alternatives }
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-MT-1 | 사용 가능 = RELEASED ∧ now < retest ∧ now < expiry ∧ qty ≥ 요청량 ∧ 원료 코드 일치 | REQ-MT-002 |
| INV-MT-2 | 기한 경과는 조회 시 Clock으로 계산, 사유 코드 5종 | REQ-MT-002, NFR-DI-001 |
| INV-MT-3 | 재시험 결과 입력(QA) 시 새 재시험일, 사유 필수 + 감사 | REQ-MT-001 |
| INV-MT-4 ✎ | 수량 차감은 `MaterialConsumed`·`PackagingMaterialConsumed` 처리로만(멱등, 음수 불가 → dead-letter + 경고) | REQ-MT-001 |
| INV-MT-5 | 대체 후보 = 같은 원료 코드·사용 가능·재시험일 빠른 순(FEFO) | REQ-DP-001 |
| INV-MT-6 🆕 | 입고 시 납품명·내부 코드·입고일·공급사·제조사 LOT·수량 필수, 초기 상태 QUARANTINE | REQ-MT-003 |
| INV-MT-7 🆕 | 포장재 LOT(`kind=PACKAGING`)도 INV-MT-1~5 동일 적용 | REQ-MT-004 |

발행: `MaterialLotReleased`, `MaterialLotRejected`. 구독: `MaterialConsumed`, `PackagingMaterialConsumed`. 발행(D05): `MaterialRegistered`, `MaterialUpdated`. 제공: `LotEligibility`, `MaterialCatalog.ListAll`(RC 재동기화 전용).

### 2.8 DP 칭량 (핵심)

```mermaid
classDiagram
    class DispenseOrder {
      +id  +batch_id  +step_id  +material_code
      +target_qty  +tolerance_pct
      +state OPEN|IN_PROGRESS|COMPLETED
    }
    class DispenseRecord {
      +lot_id  +scale_id  +gross  +tare  +net
      +source SCALE|MANUAL  +reason  +verified_sig_id
      +label_data
    }
    DispenseOrder "1" *-- "*" DispenseRecord
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-DP-1 | `BatchCreated` → 원료 지시마다 `DispenseOrder(OPEN)` 생성, 멱등 | REQ-DP-001 |
| INV-DP-2 | LOT 부적합 → 기록 없이 `DP_LOT_NOT_ELIGIBLE` + 사유 + 대체 후보 3개, `dispensing.scan.BLOCKED` | REQ-DP-001, REQ-AU-004 |
| INV-DP-3 | 저울 `CheckScale` 실패 → `DP_SCALE_NOT_READY` | REQ-DP-004 |
| INV-DP-4 | `net = gross − tare`, 오차 범위 안일 때만 확정, 밖이면 `DP_OUT_OF_TOLERANCE` | REQ-DP-002 |
| INV-DP-5 | 출처 SCALE 기본, MANUAL은 사유 + VERIFIED 서명(검토 예외) | REQ-DP-003 |
| INV-DP-6 | 여러 LOT 분할 칭량 허용, 합계가 오차 안이면 COMPLETED | REQ-DP-002 |
| INV-DP-7 | 확정 시 `MaterialConsumed`, 단계의 모든 지시 완료 시 `DispenseCompleted` | REQ-GN-001 |
| INV-DP-8 | 칭량 단계 완료 게이트: 모든 지시 COMPLETED, 아니면 `DP_DISPENSE_INCOMPLETE` | REQ-BT-004 |
| INV-DP-9 🆕 | 확정된 칭량 기록마다 라벨 데이터(원료명·LOT·실측량·배치 번호) 생성, 기록과 같은 tx | REQ-DP-005 |

발행: `MaterialConsumed`, `DispenseCompleted`. 구독: `BatchCreated`. 제공: `DispenseQuery`. 사용: `LotEligibility`, `EquipmentReadiness.CheckScale`.

### 2.9 EQ 설비청소

```mermaid
classDiagram
    class Equipment {
      +id  +code  +equipment_class  +room_id
      +service_state ACTIVE|OUT_OF_SERVICE
      +cleaning_state CLEAN|DIRTY|IN_USE
      +cleaned_at  +clean_expires_at  +dirty_since
      +in_use_batch_id, in_use_step_id
      +dirty_hold_exceeded bool
    }
    class Room { +id  +cleaning_state  +cleaned_at  +clean_expires_at }
    class CleaningRecord { +performed_by  +verified_by  +at }
    class ScaleCheck { +result PASS|FAIL  +measured  +expires_at }
    class LineClearance { +room_id  +batch_id  +checklist  +performed_sig_id  +verified_sig_id }
    Equipment "1" *-- "*" CleaningRecord
    Equipment "1" *-- "*" ScaleCheck
    Room "1" *-- "*" CleaningRecord
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-EQ-1 | 사용 가능 = CLEAN ∧ now < clean_expires_at ∧ ACTIVE. 사유 `EQ_NOT_CLEAN`/`EQ_CLEAN_EXPIRED`/`EQ_OUT_OF_SERVICE` | REQ-EQ-001, REQ-EQ-002 |
| INV-EQ-2 ✎ | CEHT(청소 유효기간)·DEHT(미청소 허용)는 설비 등급별 설정. `clean_expires_at = cleaned_at + CEHT` | REQ-EQ-001 |
| INV-EQ-3 ✎ | DIRTY 상태로 DEHT 초과 → `DIRTY_HOLD_EXCEEDED` 표시, 이후 청소해도 기록 유지(검토 예외) | REQ-EQ-004 |
| INV-EQ-4 | 청소 기록 확인자 ≠ 수행자 | REQ-SG-002 |
| INV-EQ-5 | 저울 사용 가능 = INV-EQ-1 ∧ 당일 점검 PASS ∧ now < 점검 만료 | REQ-DP-004 |
| INV-EQ-6 | 실(room)도 같은 청소 규칙, 설비 판정에 소속 실 상태 포함 | REQ-EQ-001 |
| INV-EQ-7 | 착수 설비 class = 레시피 단계 equipment_class, 아니면 `EQ_WRONG_EQUIPMENT_CLASS` | REQ-BT-004 |
| INV-EQ-8 | Readiness 사유가 있으면 착수 차단 | REQ-EQ-002 |
| INV-EQ-9 | 한 설비는 동시에 한 배치 단계만 IN_USE — `EQ_IN_USE_BY_OTHER_BATCH` | REQ-BT-004 |
| INV-EQ-10 ✎ | IN_USE 전이는 착수 tx의 예약(INV-EQ-12)으로. `StepCompleted` → DIRTY(dirty_since=완료 시각) + 예약 해제, 멱등 | REQ-EQ-001, REQ-EQ-005 |
| INV-EQ-11 | 포장 착수 전 해당 실·배치 라인 클리어런스(전 항목 + 수행자·확인자 서명, 직전 포장 배치 이후) — `EQ_LINE_CLEARANCE_MISSING` | REQ-EQ-003 |
| INV-EQ-12 🆕 | `Reserve`는 호출자 tx에서 `UPDATE … SET cleaning_state='IN_USE', in_use_batch_id=$batch, in_use_step_id=$step WHERE id=$1 AND cleaning_status='CLEAN' AND in_use_step_id IS NULL AND clean_expires_at > now`, 0행 → 사유 반환(착수 tx 전체 롤백) | REQ-BT-004, REQ-BT-005 |

구독: `StepCompleted`. 발행: `DirtyHoldExceeded`, (D05) `EquipmentClassRegistered`, `EquipmentClassUpdated`. 제공: `EquipmentReadiness{Check, CheckScale, LineClearanceValid}`, `EquipmentReservation.Reserve`, `EquipmentClassCatalog.ListAll`(RC 재동기화 전용).

### 2.10 HT 보관시간 (핵심)

```mermaid
classDiagram
    class HoldClock {
      +id  +batch_id  +rule_code(H1~H5)
      +from_step  +to_step
      +started_at  +warn_at  +deadline
      +state RUNNING|STOPPED|EXCEPTION_APPROVED
      +warned_at  +exceeded_at  +stopped_at
      +exception_deviation_id  +exception_sig_id
    }
```

`RUNNING` 안의 `WARNING/EXCEEDED`는 저장 상태가 아니라 조회 시 계산(INV-HT-5).

| ID | 불변식 | REQ |
|---|---|---|
| INV-HT-1 | `StepCompleted(from)` → 규칙마다 시계 시작, deadline·warn_at 계산, 멱등 | REQ-HT-001 |
| INV-HT-2 | `StepStarted(to)` → 시계 STOPPED, 초과 여부 확정 | REQ-HT-001 |
| INV-HT-3 | now ≥ deadline ∧ 예외 승인 없음 → `HT_HOLD_TIME_EXCEEDED` | REQ-HT-003 |
| INV-HT-4 | 예외 승인 = QA APPROVED + 사유 + 연결 일탈 ID 필수 | REQ-HT-003 |
| INV-HT-5 | 상태는 조회 시 계산, Warning/Exceeded 이벤트는 정확히 1회(스케줄러 30초) | REQ-HT-002 |
| INV-HT-6 | `HoldTimeExceeded` → DV 일탈 자동 생성 | REQ-DV-001 |

발행: `HoldTimeWarning`, `HoldTimeExceeded`, `HoldTimeExceptionApproved`. 구독: `StepCompleted`, `StepStarted`. 제공: `HoldTimeGate`, `ActiveClocks`.

### 2.11 QC 품질IPC

```mermaid
classDiagram
    class IpcSeries {
      +batch_id  +step_id  +test_code
      +consecutive_fail  +excursion_seq
    }
    class IpcResult {
      +sample_no  +value  +individual_values
      +verdict PASS|FAIL
      +measured_by  +instrument_id  +measured_at
      +source SCALE|INSTRUMENT|MANUAL|LINESIM
      +corrects_result_id  +reason
    }
    IpcSeries "1" *-- "*" IpcResult
```

애그리거트 = (batch, step, test_code) 연속 판정 단위 → 연속 이탈 1회 발행을 한 애그리거트 안에서 보장.

| ID | 불변식 | REQ |
|---|---|---|
| INV-QC-1 | 단계 IN_PROGRESS일 때만 입력(BT `StepState`), 아니면 `QC_STEP_NOT_IN_PROGRESS` | REQ-QC-001 |
| INV-QC-2 | `lsl ≤ v ≤ usl` → PASS, 규격은 BT `IpcSpecs`(스냅샷) | REQ-QC-001 |
| INV-QC-3 ✎ | 샘플 단위 입력, n개 측정은 **샘플 평균 1값으로 판정**하고 개별값 저장(D03 확정) | REQ-QC-001 |
| INV-QC-4 | 연속 FAIL ≥ limit → `IpcExcursionDetected` 구간 1회, PASS 시 초기화 | REQ-QC-002 |
| INV-QC-5 | 정정은 원본 유지 + 정정 행(사유 필수), 판정은 최신 유효값 | NFR-DI-003, REQ-QC-003 |
| INV-QC-6 🆕 | 측정마다 측정자·서버 시각·시험기 ID 필수, 값은 시험 항목의 물리적 범위(예: 무게 > 0) 밖이면 `QC_VALUE_OUT_OF_PHYSICAL_RANGE`, 수기 입력은 사유 필수 | REQ-QC-003 |

발행: `IpcResultRecorded`, `IpcExcursionDetected`. 제공: `IpcCommands`(LS용). 사용: BT `StepQuery`.

### 2.12 DV 일탈 (핵심)

```mermaid
classDiagram
    class Deviation {
      +id  +dev_no  +batch_id
      +source_key  +severity MINOR|MAJOR|CRITICAL
      +state OPEN|UNDER_INVESTIGATION|PENDING_APPROVAL|CLOSED
      +refs  +assignee_id
      +root_cause  +impact_assessment
      +hold_requested  +hold_release_requested
      +closed_sig_id
    }
    class Capa { +action  +owner  +due  +not_required_reason }
    Deviation "1" *-- "*" Capa
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-DV-1 | 출처별 `source_key` 유일로 중복 생성 방지 | REQ-DV-001 |
| INV-DV-2 | 심각도 기본 매핑(IPC·HT → MAJOR, 공정 파라미터 → MINOR) | REQ-DV-002 |
| INV-DV-3 | MAJOR·CRITICAL 생성 → `BatchHoldRequested` (같은 tx) | REQ-DV-002 |
| INV-DV-5 | 번호 `DEV-<YY>-<4자리>` 빈틈 없이 | REQ-DV-001 |
| INV-DV-6 | 생성 시 관련 기록 참조(`refs`) 저장 | REQ-RV-001 |
| INV-DV-7 | 승인 요청 전 근본 원인·영향 평가·CAPA(또는 불필요 근거) 필수 | REQ-DV-003 |
| INV-DV-8 | 종결 = QA APPROVED, 서명자 ≠ 조사 담당자 | REQ-DV-003 |
| INV-DV-9 | 보류 해제 요청은 QA + 사유 + APPROVED, 종결 전 가능(출하는 종결 후만) | REQ-DV-003, REQ-RV-002 |
| INV-DV-10 | 종결 시 `DeviationClosed`, 보류 남아 있으면 `BatchHoldReleaseRequested` 같은 tx | REQ-DV-003 |

(INV-DV-4는 BT 소유 — §2.6)

발행: `DeviationRaised`, `BatchHoldRequested`, `DeviationInvestigationStarted`, `BatchHoldReleaseRequested`, `DeviationClosed`. 구독: `IpcExcursionDetected`, `HoldTimeExceeded`, `ProcessParameterExcursion`. 제공: `DeviationQuery.OpenByBatch`.

### 2.13 GN 계보

```mermaid
classDiagram
    class GenealogyLink {
      +from_node  +to_node
      +from_type, to_type
      +qty  +uom
      +source_event_id
      +voided_by  +void_reason
    }
```

| ID | 불변식 | REQ |
|---|---|---|
| INV-GN-1 | 노드 유형 5종(MATERIAL_LOT, BATCH, INTERMEDIATE, PACKAGING_LOT, PACKAGING_MATERIAL_LOT) | REQ-GN-001, REQ-GN-002 |
| INV-GN-2 ✎ | 링크는 이벤트에서만(`unique(from,to,source_event_id)`): `MaterialConsumed`, `StepCompleted`, `PackagingLotProduced`, `PackagingMaterialConsumed` | REQ-GN-001, REQ-GN-002 |
| INV-GN-3 | 링크는 추가만, 정정은 `voided_by` + 사유 | NFR-DI-003 |
| INV-GN-4 | 정방향 A→…→P 이면 역방향 P에서 A 도달 | REQ-GN-001, REQ-GN-002 |

구독: `BatchCreated`, `StepCompleted`, `MaterialConsumed`, `PackagingLotProduced`, `PackagingMaterialConsumed`, `BatchReleased/Rejected`(노드 표시). 제공: `Trace`.

### 2.14 LS LineSim연동 — 애그리거트 없음 (수신 로그만)

| ID | 불변식 | REQ |
|---|---|---|
| INV-LS-1 | 외부 이벤트 ID로 중복 수신 무시 | REQ-LS-001 |
| INV-LS-2 | 번역 실패·도메인 차단은 수신 로그에 결과 기록, 재생은 계속 | REQ-LS-002 |
| INV-LS-3 | 행위자 `linesim` + `source=LINESIM`, 서명 필요 명령은 자동 수행 안 함 | REQ-LS-001, REQ-RV-001 |
| INV-LS-4 | 저장 시각은 서버 Clock, 원래 시각은 payload 보존 | NFR-DI-001 |

사용: BT `StepCommands`, QC `IpcCommands` (contract 명령 포트 — 소유 컨텍스트가 자기 tx·규칙으로 실행).

### 2.15 RV 검토출하 (핵심)

```mermaid
classDiagram
    class BatchReview {
      +id  +batch_id  +reviewer_id
      +state IN_REVIEW|RELEASED|REJECTED
      +total_record_count  +exception_count
      +decision_sig_id  +decided_at
    }
    class ReviewException {
      +type  +ref_id  +summary
      +acknowledged_by  +acknowledged_at  +comment
    }
    BatchReview "1" *-- "*" ReviewException
```

읽기 모델(`review.exception_projection`)은 애그리거트가 아니라 프로젝션 — 이벤트 + 감사 BLOCKED에서 재구축 가능.

| ID | 불변식 | REQ |
|---|---|---|
| INV-RV-1 | 예외 유형 10종(설정 가능) | REQ-RV-001, REQ-RV-004 |
| INV-RV-2 | 읽기 모델 = 이벤트 + 감사 BLOCKED, 멱등·재구축 가능 | REQ-RV-001 |
| INV-RV-3 ✎ | 검토 시작 = QA + BT `BatchState = COMPLETED`(조회) → `BatchReview` 생성 + `ReviewStarted` 발행. BT가 정책으로 `UNDER_REVIEW` 전이(INV-BT-19) | REQ-RV-001 |
| INV-RV-4 | 예외 항목마다 QA "확인함"(감사 기록, 서명 아님), 미확인 있으면 결정 불가 | REQ-RV-001 |
| INV-RV-5 | 지표: 전체 기록 수 vs 예외 수 → 감소율 | REQ-RV-006 |
| INV-RV-6 | 검토 시작 시 SG `VerifyAll`, 실패는 `SIGNATURE_INVALID` 예외 | REQ-SG-004 |
| INV-RV-7 | 승인 선행조건(모두 평가): 미종결 일탈 0(DV `OpenByBatch`, 결정 시점 직접 조회) · 미확인 예외 0 · 보류 아님(BT `HoldState`) · 서명 검증 실패 0 | REQ-RV-002 |
| INV-RV-8 | 승인·거부 = QA APPROVED 서명(`display_meaning` "출하 승인"/"출하 거부"), 대상 = 검토 요약 스냅샷 | REQ-RV-003 |
| INV-RV-9 ✎ | 결정은 1회·번복 불가. `BatchReleased`/`BatchRejected` 발행 → BT 정책이 `RELEASED`/`REJECTED` 전이 | REQ-RV-003 |
| INV-RV-10 | 결정자는 해당 배치 단계 수행자·확인자가 아님 — `RV_NOT_INDEPENDENT` | REQ-RV-003 |

발행: `ReviewStarted`, `BatchReleased`, `BatchRejected`. 구독: 모든 업무 이벤트(읽기 모델). 사용: BT `StepQuery`, DV `OpenByBatch`, SG `VerifyAll`, AU `AuditQuery`.

---

## 3. 불변식 집계

| 컨텍스트 | 기존 | 🆕 | 합계 |
|---|---|---|---|
| PL | 4 | 0 | 4 |
| AU | 9 | 0 | 9 |
| ID | 5 | 2 | 7 |
| SG | 9 | 0 | 9 |
| RC | 10 | 1 | 11 |
| BT | 17 | 4 | 21 (+ BT 소유 INV-DV-4, INV-SG-7) |
| MT | 5 | 2 | 7 |
| DP | 8 | 1 | 9 |
| EQ | 11 | 1 | 12 |
| HT | 6 | 0 | 6 |
| QC | 5 | 1 | 6 |
| DV | 10 | 0 | 10 |
| GN | 4 | 0 | 4 |
| LS | 4 | 0 | 4 |
| RV | 10 | 0 | 10 |
| **계** | **117** | **12** | **129** |

모든 불변식에 REQ/NFR 연결 있음. 불변식이 직접 대응하지 않는 MVP 요구사항은 REQ-AU-005(엔터티 이력 조회), REQ-RV-005(정정 표시 출력), NFR-PERF-001(성능 목표) 3개뿐이다. 모두 조회·출력·성능 요구사항이라 각 작업의 시험이 직접 다룬다. (표에서 INV-SG-7은 SG·BT 두 절에 나오지만 1개로 셈)

---

## 4. 정책 목록 (다른 애그리거트를 바꾸는 규칙 — 모두 이벤트 + 정책)

| ID | 정책 ("~하면 ~한다") | 트리거 이벤트 (발행) | 실행 (컨텍스트·애그리거트) | 불변식 |
|---|---|---|---|---|
| P-01 | 배치가 생성되면 → 원료 지시마다 칭량 지시를 만든다 | `BatchCreated` (BT) | DP `DispenseOrder` | INV-DP-1 |
| P-02 | 단계가 완료되면 → 다음 구간 보관 시계를 시작한다 | `StepCompleted` (BT) | HT `HoldClock` | INV-HT-1 |
| P-03 | 구간 끝 단계가 착수되면 → 보관 시계를 멈춘다 | `StepStarted` (BT) | HT `HoldClock` | INV-HT-2 |
| P-04 | 경고 시각·한계가 지나면 → 경고·초과를 1회 알린다 (시간 트리거) | 스케줄러(Clock) | HT `HoldClock` | INV-HT-5 |
| P-05 | 단계가 완료되면 → 사용 설비를 DIRTY로 바꾸고 예약을 푼다 | `StepCompleted` (BT) | EQ `Equipment` | INV-EQ-10 |
| P-06 | 소비·산출이 일어나면 → 계보 링크를 만든다 | `MaterialConsumed`, `StepCompleted`, `PackagingLotProduced`, `PackagingMaterialConsumed` | GN `GenealogyLink` | INV-GN-2 |
| P-07 | 원료가 칭량되면 → LOT 수량을 차감한다 | `MaterialConsumed` (DP) | MT `MaterialLot` | INV-MT-4 |
| P-08 | 포장재가 사용되면 → 포장재 LOT 수량을 차감한다 | `PackagingMaterialConsumed` (BT) | MT `MaterialLot` | INV-MT-4 |
| P-09 | IPC가 연속 N회 이탈하면 → 일탈(MAJOR)을 만든다 | `IpcExcursionDetected` (QC) | DV `Deviation` | INV-DV-1, -2 |
| P-10 | 보관 시간이 초과되면 → 일탈(MAJOR)을 만든다 | `HoldTimeExceeded` (HT) | DV `Deviation` | INV-HT-6, INV-DV-1 |
| P-11 | 공정 조건이 범위를 벗어나면 → 일탈(MINOR)을 만든다 | `ProcessParameterExcursion` (BT) | DV `Deviation` | INV-BT-10, INV-DV-1 |
| P-12 | 중대 일탈로 보류가 요청되면 → 배치를 보류한다 | `BatchHoldRequested` (DV) | BT `Batch` | INV-DV-4 |
| P-13 | 보류 해제가 요청되면 → 해당 보류 사유를 해제한다 | `BatchHoldReleaseRequested` (DV) | BT `Batch` | INV-DV-4 |
| P-14 | 검토가 시작되면 → 배치를 UNDER_REVIEW로 바꾼다 | `ReviewStarted` (RV) | BT `Batch` | INV-BT-19 |
| P-15 | 출하가 결정되면 → 배치를 RELEASED/REJECTED로 바꾼다 | `BatchReleased`/`BatchRejected` (RV) | BT `Batch` | INV-BT-19 |
| P-16 | 업무 이벤트·차단 감사가 생기면 → 검토 예외 목록에 반영한다 | 모든 업무 이벤트 + 감사 `*.BLOCKED` | RV 읽기 모델 | INV-RV-2 |
| P-17 | 원료 마스터가 등록·변경되면 → RC 원료 사본을 갱신한다 | `MaterialRegistered`/`MaterialUpdated` (MT) | RC `material_ref`(사본, 애그리거트 아님) | INV-RC-11 |
| P-18 | 설비 등급이 등록·변경되면 → RC 설비 등급 사본을 갱신한다 | `EquipmentClassRegistered`/`EquipmentClassUpdated` (EQ) | RC `equipment_class_ref` | INV-RC-11 |

정책 실패 처리(공통): 구독 처리 실패는 재시도 후 dead-letter + 운영 경고. 정책은 상대 애그리거트의 불변식을 우회하지 않는다(예: P-15는 UNDER_REVIEW가 아니면 실패).
알려진 시간 창: 정책은 비동기라 RV 결정과 새 일탈 생성 사이에 짧은 창이 있다. RV는 결정 tx에서 DV를 직접 조회해(INV-RV-7) 커밋된 일탈은 모두 막는다. 결정 직후 생성된 일탈은 출하 후 일탈로 남는다. D04 결정 4: 종결 배치에 온 보류 요청도 BT가 받아 기록하고 `post_decision_hold` 경고를 표시한다(리콜 판단은 MVP 범위 밖, `06-state-machines.md` §1-2).

---

## 5. 단계 착수·완료 선행조건 조립 (BT `StartGate` / `CompleteGate`)

BT 앱 서비스 `StartStep`은 한 tx 안에서 아래를 **모두 평가**하고(INV-BT-11) 사유를 합쳐 반환한다. 사유가 하나라도 있으면 tx 롤백 → 별도 tx로 BLOCKED 감사(INV-AU-5).

| 순서 | 검사 | 제공 | 오류 코드 | 적용 단계 |
|---|---|---|---|---|
| 1 | 역할 권한 | ID (미들웨어) | `ID_FORBIDDEN` | 전체 |
| 2 | 단계 상태·순서 | BT 자체 | `BT_SEQUENCE_VIOLATION`, `BT_INVALID_STEP_STATE` | 전체 |
| 3 | 배치 보류 | BT 자체 | `BT_BATCH_ON_HOLD` | 전체 |
| 4 | 설비 class 일치 | EQ `EquipmentReadiness.Check` | `EQ_WRONG_EQUIPMENT_CLASS` | 설비 사용 단계 |
| 5 | 설비·실 청소 상태·유효기간·정비 | EQ `EquipmentReadiness.Check` | `EQ_NOT_CLEAN`, `EQ_CLEAN_EXPIRED`, `EQ_OUT_OF_SERVICE` | 설비 사용 단계 |
| 6 | 보관 시간 | HT `HoldTimeGate.Check` | `HT_HOLD_TIME_EXCEEDED` | 보관 규칙의 to_step |
| 7 | 라인 클리어런스 | EQ `EquipmentReadiness.LineClearanceValid` | `EQ_LINE_CLEARANCE_MISSING` | 포장 |
| 8 | **설비 예약**(쓰기, 1~7 통과 시만) | EQ `EquipmentReservation.Reserve`(호출자 tx) | `EQ_IN_USE_BY_OTHER_BATCH` | 설비 사용 단계 |
| 9 | 단계 조건부 UPDATE | BT 자체 | `BT_CONCURRENT_MODIFICATION` | 전체 |

`CompleteStep`의 `CompleteGate`:

| 검사 | 제공 | 오류 코드 | 적용 |
|---|---|---|---|
| 상태 IN_PROGRESS, 보류 아님 | BT | `BT_INVALID_STEP_STATE`, `BT_BATCH_ON_HOLD` | 전체 |
| 필수 기록(params·수율) 입력 | BT | `BT_RECORDS_INCOMPLETE` | 전체 |
| 칭량 완료 | DP `DispenseQuery.IsComplete` | `DP_DISPENSE_INCOMPLETE` | 칭량 단계 |
| 포장재 LOT 적합 | MT `LotEligibility.Check` | `MT_LOT_NOT_ELIGIBLE` | 포장 |
| PERFORMED(+VERIFIED) 서명 | SG `Sign` | `SG_*` | 전체(확인 필요 단계는 2인) |

```go
// internal/batch/app — 개념 코드
type StartGate interface {
    Check(ctx context.Context, tx pgx.Tx, req StartRequest) []BlockReason // 차단 사유 전부
}
// 구현: compositeGate{sequence, hold, eqReadiness, holdTime, lineClearance}
// 통과 후 reservation.Reserve(ctx, tx, …) → step 조건부 UPDATE → audit → outbox
```

---

## 6. 트랜잭션 경계 요약

| 명령 | 한 tx에서 바뀌는 것 | 원칙 예외 여부 |
|---|---|---|
| 대부분의 명령 | 애그리거트 1 + 감사 + (서명) + outbox | 아님 (AU·SG는 호출자 tx 참여 포트) |
| BT `StartStep` | Batch + EQ `Equipment`(예약) + 감사 + outbox | **예외** — 결정 2. EQ 코드가 EQ 테이블만 변경, 동시 사용을 tx로 예방 |
| RC `MakeEffective` | MasterRecipe(새 버전 EFFECTIVE + 이전 SUPERSEDED) | 아님 — 결정 5로 한 애그리거트 |
| DV `RaiseDeviation` | Deviation + outbox(`DeviationRaised` + `BatchHoldRequested`) | 아님 |
| BT `CompletePackagingStep` | Batch(포장 LOT·포장재 사용) + outbox 2건 | 아님 — 결정 1 |
| RV `ApproveRelease` | BatchReview + 서명 + outbox, DV 행은 `FOR SHARE` 읽기만 | 아님 |

---

## 7. 교차 컨텍스트 쓰기 점검 (0건)

| 경로 | 방식 | 판정 |
|---|---|---|
| DV → BT 보류·해제 | 이벤트 + BT 정책(P-12, P-13) | 교차 쓰기 아님 |
| RV → BT 상태(UNDER_REVIEW·RELEASED·REJECTED) | 이벤트 + BT 정책(P-14, P-15) — T-RV01/02의 "BT 명령" 문구 수정 | 교차 쓰기 아님 |
| DP·BT → MT 수량 | 이벤트 + MT 정책(P-07, P-08) | 교차 쓰기 아님 |
| BT → HT·EQ·GN | 이벤트 + 정책(P-02, P-03, P-05, P-06) | 교차 쓰기 아님 |
| QC·HT·BT → DV | 이벤트 + 정책(P-09~P-11) | 교차 쓰기 아님 |
| BT → EQ 예약 | EQ contract 포트, EQ 코드가 EQ 테이블만 변경(호출자 tx) | 교차 쓰기 아님 |
| 전체 → AU, SG | contract 포트, 제공 컨텍스트가 자기 테이블만 변경(호출자 tx) | 교차 쓰기 아님 |
| LS → BT·QC | contract 명령 포트, 소유 컨텍스트가 실행 | 교차 쓰기 아님 |
| RV → DV | `OpenByBatch` 조회(`FOR SHARE`) | 읽기 |

**어떤 컨텍스트도 다른 컨텍스트 스키마의 테이블에 SQL을 실행하지 않는다.** 구현 단계에서는 archtest R1~R7(import 경계)과 **R8(`adapter/postgres` SQL의 스키마 참조 검사)**로 강제한다. DB 역할은 `mes_app` 하나(D05 결정 3 — 호출자 tx 참여 포트와 역할 전환이 충돌하지 않도록).

---

## 8. C02 초안과 달라진 점 (→ C02·작업 문서 갱신)

| # | 항목 | C02 초안 | 확정 | 갱신한 문서 |
|---|---|---|---|---|
| 1 | QC 애그리거트 | `IpcSession(+IpcResult)` | `IpcSeries(+IpcResult)` — 연속 판정 단위 | C02 §2 |
| 2 | EQ 애그리거트 | Equipment, Room | + `LineClearance` | C02 §2 |
| 3 | BT 책임 | 생성·착수·완료·순서·보류 | + 작업지시 발행, 포장 LOT·포장재 기록 | C02 §2 |
| 4 | 작업지시 발행 이름 | (T-BT01) `RELEASED_TO_FLOOR`, `BatchReleasedToFloor` | `ISSUED`, `BatchIssued`, 컬럼 `issued_at/by` | C02 §5·§6, T-BT01, D04, 용어집 |
| 5 | `DispenseCompleted` → BT | 이벤트로 BT에 전달 | BT는 `DispenseQuery` 조회(완료 게이트), 이벤트는 RV만 구독 | C02 §3·§5 |
| 6 | HT 게이트 이름 | `HoldGate` | `HoldTimeGate` (작업 문서 T-HT01과 통일) | C02 §3 |
| 7 | 설비 동시 사용 | 언급 없음 | `EquipmentReservation.Reserve`(호출자 tx) | C02 §3, T-EQ02 |
| 8 | RV → BT | RV는 읽기 모델만 | RV가 `ReviewStarted`·`BatchReleased/Rejected` 발행 → BT 정책 | C02 §3·§5, T-RV01, T-RV02 |
| 9 | 서명 의미 | 3종 | 3종 유지, T-SG01의 `REVIEWED` 삭제 | T-SG01 |
| 10 | 이벤트 추가 | — | `RecipeVersionMadeEffective`, `BatchIssued`, `ProcessParameterExcursion`, `PackagingMaterialConsumed`, `MaterialLotReleased/Rejected`, `DeviationInvestigationStarted`, `ReviewStarted` | C02 §5 |
| 11 | DeviationRaised 구독 | BT, RV | RV만 (BT는 `BatchHoldRequested`로만 반응) | C02 §5 |
| 12 | CEHT/DEHT 적용 | — | T-EQ01의 DEHT/CHT 혼동 수정: 유효기간 = CEHT, 미청소 한계 = DEHT | T-EQ01 |
| 13 | 배치 상태 | — | 8개 상태 + 별도 축 `HoldState` | 용어집, D04 |
| 14 | 포장재 LOT 소유 | 미정(G2) | MT `MaterialLot(kind=PACKAGING)` | C02 §2 |
| 15 | 공정 조건 판정(G1) | 미정 | BT (INV-BT-10) | — |
| 16 | LS 호출 대상 | "번역된 명령" | BT `StepCommands`, QC `IpcCommands` contract 포트 | C02 §3 |
| 17 | 병렬 단계 | (T-BT03 미결) | MVP 병렬 단계 없음 — 배치당 IN_PROGRESS 1개 | T-BT03 |
