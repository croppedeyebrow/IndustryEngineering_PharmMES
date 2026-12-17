# 04 — 컨텍스트 맵 (확정)

| 항목 | 내용 |
|---|---|
| 목적 | 15개 컨텍스트의 책임·경계·관계·이벤트·포트를 확정한다. Go 패키지(`internal/<ctx>`)와 DB 스키마의 기준 |
| 작업 | D03 · 브랜치 `docs/D03-domain-model` |
| 근거 | C02 초안, `docs/design/01~03`, `docs/srs/SRS.md`, `docs/tasks/03_구현/**`(작업 문서의 포트·이벤트), C05 |
| 연관 | `05-domain-model.md`(애그리거트·불변식·정책), C02(요약본 — 이 문서가 기준), S01 `scaffold.ps1` 컨텍스트 표 |
| 상태 | v1 동결(D08, 2026-12-17) — 이후 변경 규칙은 `10-design-review.md` §4 |

---

## 1. 컨텍스트 목록 (15)

| 코드 | 패키지 | 분류 | 책임 (한 줄) | 애그리거트 | DB 스키마 |
|---|---|---|---|---|---|
| PL | `platform` | 일반 | 트랜잭션·outbox·inbox·멱등성 키·시계·에러 모델 — **업무 규칙 없음** | 없음 | `platform` |
| AU | `audit` | 일반 | 추가만 가능한 감사 원장, 해시 체인, 무결성 검증 | `AuditEntry` | `audit` |
| ID | `identity` | 일반 | 사용자·역할·세션·재인증 | `User`, `Session` | `identity` |
| SG | `signature` | 일반 | 서명 의미 3종과 대상 해시 바인딩, 서명 검증 | `Signature` | `signature` |
| RC | `recipe` | 지원 | 마스터 레시피 작성·버전·승인·유효화 | `MasterRecipe`(+`RecipeVersion`) | `recipe` |
| BT | `batch` | **핵심** | 배치 생성·작업지시 발행, 단계 착수·완료, 순서·게이트, 보류, 포장 LOT·포장재 기록 | `Batch`(+`Step`, `BatchHold`) | `batch` |
| MT | `material` | 지원 | 원료·포장재 LOT의 상태·재시험일·사용기한·수량, 사용 가능 판정 | `MaterialLot` | `material` |
| DP | `dispensing` | **핵심** | 칭량 지시·칭량 기록·허용 오차 판정·원료 소비 | `DispenseOrder`(+`DispenseRecord`) | `dispensing` |
| EQ | `equipment` | 지원 | 설비·실·저울의 청소 상태·유효기간, 저울 점검, 사용 예약, 라인 클리어런스 | `Equipment`, `Room`, `LineClearance` | `equipment` |
| HT | `holdtime` | **핵심** | 중간 제품 보관 시간 시계, 경고·초과, QA 예외 승인 | `HoldClock` | `holdtime` |
| QC | `quality` | 지원 | IPC 입력·규격 판정·연속 이탈 감지 | `IpcSeries`(+`IpcResult`) | `quality` |
| DV | `deviation` | **핵심** | 일탈 생성·조사·CAPA·종결, 보류 요청·해제 요청 | `Deviation` | `deviation` |
| GN | `genealogy` | 지원 | LOT ↔ 배치 ↔ 중간 제품 ↔ 포장 LOT 그래프, 정·역추적 | `GenealogyLink`(추가 전용 간선) | `genealogy` |
| LS | `linesim` | 지원 | 외부 시뮬레이터 이벤트 수신·번역(ACL) | 없음(수신 로그만) | `linesim` |
| RV | `review` | **핵심** | 예외 기반 배치 기록 검토, 출하 승인·거부 결정 | `BatchReview` | `review` |

> C02 초안 대비: QC 애그리거트 이름 `IpcSession` → **`IpcSeries`**(작업 문서 T-QC01의 연속 판정 단위와 일치), EQ에 `LineClearance` 애그리거트 추가, BT 책임에 포장 LOT·포장재 기록 추가(결정 1), 각 컨텍스트 애그리거트의 상세는 05 문서.

---

## 2. 컨텍스트 맵

```mermaid
flowchart LR
    RC["RC 레시피"] -- "RecipeCatalog(조회) · 공개 언어 RecipeSnapshot" --> BT["BT 배치실행"]
    EQ["EQ 설비청소"] -- "EquipmentReadiness · EquipmentReservation(호출자 tx)" --> BT
    EQ -- "CheckScale" --> DP
    HT["HT 보관시간"] -- "HoldTimeGate" --> BT
    DP["DP 칭량"] -- "DispenseQuery(완료 게이트)" --> BT
    MT["MT 원료"] -- "LotEligibility" --> DP
    BT -- "StepState · IpcSpecs" --> QC["QC 품질IPC"]
    BT -- "HoldState" --> RV["RV 검토출하"]
    DV["DV 일탈"] -- "OpenByBatch(결정 시점)" --> RV

    BT -. "StepStarted/Completed" .-> HT & EQ & GN["GN 계보"]
    BT -. "BatchCreated" .-> DP
    DP -. "MaterialConsumed" .-> MT & GN
    BT -. "PackagingLotProduced · PackagingMaterialConsumed" .-> GN & MT
    QC -. "IpcExcursionDetected" .-> DV
    HT -. "HoldTimeExceeded" .-> DV
    BT -. "ProcessParameterExcursion" .-> DV
    DV -. "BatchHoldRequested / ReleaseRequested" .-> BT
    RV -. "ReviewStarted · BatchReleased/Rejected" .-> BT & GN
    LS["LS LineSim(ACL)"] -- "StepCommands · IpcCommands" --> BT & QC
    ALL["모든 업무 컨텍스트"] -. "이벤트" .-> RV

    SG["SG 전자서명"] == "SignatureService(호출자 tx) · VerifyAll" ==> RC & BT & DP & EQ & HT & DV & RV
    ID["ID 식별인증"] == "Authenticator.Reauthenticate" ==> SG
    AU["AU 감사"] == "AuditWriter(호출자 tx) · AuditQuery" ==> ALL
```

범례: 실선 = 동기 조회/명령 포트(`contract/`), 점선 = 비동기 이벤트(outbox → inbox), 굵은 선 = 공유 커널/오픈 호스트.

### 2-1. 관계 유형

| 상류 → 하류 | 유형 | 설명 |
|---|---|---|
| RC → BT | 공개 언어 | BT는 배치 생성 시 `RecipeSnapshot`(버전 필드 `schema_version`)을 복사. 이후 RC 변경 무관 |
| EQ·HT·DP → BT | 고객-공급자 | BT가 정의한 게이트 인터페이스(`StartGate`/`CompleteGate`)를 상류 contract 구현이 채움 |
| MT·EQ → RC | 이벤트 + 사본(D05) | 원료 코드·설비 등급 마스터 변경을 이벤트로 받아 RC가 자기 사본(`material_ref`, `equipment_class_ref`) 갱신. 레시피 작성 시 동기 호출 없음 |
| MT → DP | 고객-공급자 | `LotEligibility`가 사유 코드·대체 LOT 후보까지 답함 |
| BT → QC, BT·DV → RV | 고객-공급자(조회) | 읽기 전용 조회 포트 |
| QC·HT·BT → DV, DV → BT, RV → BT | **이벤트 + 정책** | 다른 애그리거트 상태 변경은 모두 이 방식(교차 쓰기 0) |
| LS → BT·QC | 부패 방지 계층 | 외부 형식은 `internal/linesim` 밖으로 나가지 않음. 번역 후 BT·QC의 **contract 명령 포트**만 호출 |
| AU, SG, ID | 공유 커널 / 오픈 호스트 | 모든 컨텍스트가 같은 인터페이스 사용 |
| RV | 순응자 읽기 모델 | 이벤트 + 감사(BLOCKED) 구독으로 검토 프로젝션 구성, 결정만 자기 애그리거트 |

---

## 3. 경계 검증 — 같은 단어, 다른 뜻

| 단어 | 컨텍스트별 뜻 | 처리 |
|---|---|---|
| **LOT** | MT: 입고 원료·포장재 단위 / BT·GN: 포장 공정 산출 완제품 단위 | 이름 분리 `MaterialLot` / `PackagingLot`. 포장재는 `MaterialLot`(유형 `PACKAGING`) |
| **Release / 발행·출하** | BT: 작업지시를 현장에 내림 / RV: QA 출하 승인 / MT: 원료 시험 적합 판정 | BT 쪽을 **`Issue`로 개명**: 상태 `RELEASED_TO_FLOOR` → `ISSUED`, 이벤트 `BatchReleasedToFloor` → `BatchIssued`. MT `LotState.RELEASED`는 "품질 적합"이라 RV 출하와 의미가 같은 계열이고 컨텍스트가 달라 유지 |
| **Hold** | BT: 배치 보류(진행 금지) / HT: 보관 시간(Hold Time) / EQ: 설비 보관 시간(CEHT/DEHT) | 코드 이름으로 구분 `BatchHold`·`HoldState` / `HoldClock`·`HoldTime` / `CleanHoldTime`·`DirtyHoldTime`. 화면 문구는 "보류" / "보관 시간" / "청소 유효기간" |
| **Gate** | BT: 착수·완료 선행조건 인터페이스 / HT: 보관 시간 게이트 구현 | `StartGate`·`CompleteGate`는 BT 소유 인터페이스, HT·EQ·DP는 구현만 제공 |
| **상태(State)** | Batch 진행 상태 / 배치 보류 축 / 설비 청소 상태 / LOT 시험 상태 | 타입 분리: `BatchState`, `HoldState`, `CleaningState`, `LotState` |
| **확인(Verify)** | SG: 2인 확인 서명 `VERIFIED` / RV: 예외 항목 "확인함"(acknowledge) / AU: 해시 체인 검증 | RV 쪽은 **서명이 아님** — `Acknowledge`(감사 기록). AU는 `VerifyChain`. SG만 `VERIFIED` (결정 4) |
| **수량(Qty)** | MT: 재고 잔량 / DP: 칭량 실측(무게) / BT: 포장재 사용 개수 | 단위(uom) 필수, 무게와 개수 혼용 금지 — 포장재는 개수(결정 1) |

---

## 4. 이벤트 카탈로그 (확정)

> 이름은 과거형 사실. payload 타입은 발행 컨텍스트의 `contract/events.go`. 구독은 모두 멱등(`platform.inbox_dedup`).

| 이벤트 | 발행 | 구독 → 정책 | 주요 필드 | 작업 |
|---|---|---|---|---|
| `RecipeVersionApproved` | RC | (RV 감사 표시) | recipe_id, version, approved_by, signature_id | T-RC02 |
| `RecipeVersionMadeEffective` | RC | — (BT는 조회 포트 사용) | recipe_id, version_id, product_code | T-RC02 |
| `BatchCreated` | BT | DP(칭량 지시 생성), GN, RV | batch_id, batch_no, recipe_version_id, product_code, planned_qty | T-BT01 |
| `BatchIssued` ✎ | BT | RV | batch_id, issued_by | T-BT01 |
| `BatchCancelled` 🆕 | BT | DP(칭량 지시 CANCELLED), RV | batch_id, reason | T-BT01 (D04) |
| `StepStarted` | BT | HT(시계 정지), GN, RV (EQ IN_USE는 착수 tx의 예약으로 이미 반영) | batch_id, step_id, step_code, equipment_id, at | T-BT02 |
| `StepCompleted` | BT | HT(시계 시작), EQ(DIRTY + 예약 해제), GN(중간 제품), RV | batch_id, step_id, step_code, at, yield | T-BT02 |
| `ProcessParameterExcursion` 🆕 | BT | DV(일탈 MINOR), RV | batch_id, step_id, param_code, value, range | T-BT02 |
| `BatchCompleted` | BT | RV | batch_id | T-BT02 |
| `BatchHeld` / `BatchHoldReleased` | BT | RV, GN(노드 표시) | batch_id, deviation_id, reason | T-DV01 |
| `PackagingLotProduced` | BT | GN | batch_id, packaging_lot_no, qty | T-GN01 |
| `PackagingMaterialConsumed` 🆕 | BT | MT(수량 차감), GN | batch_id, step_id, material_lot_id, qty(개수) | T-GN01 (결정 1) |
| `MaterialRegistered` / `MaterialUpdated` 🆕 | MT | RC(원료 사본 갱신) | code, name, type, uom, active, version | T-MT01 (D05) |
| `MaterialLotReleased` / `MaterialLotRejected` | MT | (RV 감사 표시) | lot_id, by | T-MT01 |
| `DispenseCompleted` | DP | RV | batch_id, step_id | T-DP01 |
| `MaterialConsumed` | DP | MT(수량 차감), GN | lot_id, qty, uom, batch_id, dispense_record_id | T-DP01 |
| `HoldTimeWarning` / `HoldTimeExceeded` | HT | DV(Exceeded → 일탈), RV, SSE | batch_id, clock_id, from_step, to_step, deadline | T-HT01 |
| `HoldTimeExceptionApproved` | HT | RV | batch_id, clock_id, deviation_id, signature_id | T-HT01 |
| `EquipmentClassRegistered` / `EquipmentClassUpdated` 🆕 | EQ | RC(설비 등급 사본 갱신) | class, name, active, version | T-EQ01 (D05) |
| `DirtyHoldExceeded` 🆕 | EQ | RV(검토 예외 `DIRTY_HOLD_EXCEEDED`) | equipment_id, last_batch_id, dirty_since | T-EQ01 (D04) |
| `IpcResultRecorded` | QC | RV | batch_id, step_id, test_code, value, verdict | T-QC01 |
| `IpcExcursionDetected` | QC | DV(일탈 MAJOR) | batch_id, step_id, test_code, consecutive_count, result_ids | T-QC01 |
| `DeviationRaised` | DV | RV | deviation_id, batch_id, severity, source_key | T-DV01 |
| `BatchHoldRequested` | DV | BT(보류 사유 추가) | batch_id, deviation_id | T-DV01 |
| `DeviationInvestigationStarted` | DV | RV | deviation_id, assignee | T-DV02 |
| `BatchHoldReleaseRequested` | DV | BT(보류 사유 해제) | batch_id, deviation_id, signature_id | T-DV02 |
| `DeviationClosed` | DV | RV | deviation_id, batch_id, signature_id | T-DV02 |
| `ReviewStarted` 🆕 | RV | BT(→ `UNDER_REVIEW`) | batch_id, review_id, reviewer | T-RV01 (결정 3) |
| `BatchReleased` / `BatchRejected` | RV | BT(→ `RELEASED`/`REJECTED`), GN | batch_id, review_id, decision, signature_id | T-RV02 (결정 3) |

✎ = 이름 변경, 🆕 = C02 초안에 없던 이벤트.

---

## 5. 포트 (`internal/<ctx>/contract/ports.go`)

| 제공 | 포트 · 메서드 | 쓰기 여부 | 사용자 | 작업 |
|---|---|---|---|---|
| AU | `AuditWriter.Write(ctx, tx, Entry)` | 자기 테이블, **호출자 tx** | 전체 | T-AU01 |
| AU | `AuditQuery.ByEntity(type,id)`, `ByBatch(batchID, actionPattern)` | 조회 | RV, 화면 | T-AU01 |
| ID | `Authenticator.Reauthenticate(ctx, userID, pw)`, `UserDirectory.Get(id)` | 실패 카운트만 자기 테이블 | SG, 화면 | T-ID01 |
| SG | `SignatureService.Sign(ctx, tx, SignRequest)` | 자기 테이블, **호출자 tx** | RC, BT, DP, EQ, HT, DV, RV | T-SG01 |
| SG | `SignatureService.VerifyAll(targets)` | 조회 | RV, OP | T-SG02 |
| RC | `RecipeCatalog.GetEffectiveVersion(productCode)`, `GetVersion(id) → RecipeSnapshot` | 조회 | BT | T-RC01 |
| BT | `StepQuery.StepState(batchID, stepID)`, `IpcSpecs(batchID, stepCode)`, `HoldState(batchID)`, `BatchState(batchID)` | 조회 | QC, RV | T-QC01, T-RV01, T-RV02 |
| BT | `StepCommands.StartStep / CompleteStep` | BT 자기 tx | LS | T-LS01 |
| MT | `MaterialCatalog.ListAll()` — RC 사본 재동기화 전용(관리 명령) | 조회 | RC | T-MT01 (D05) |
| EQ | `EquipmentClassCatalog.ListAll()` — RC 사본 재동기화 전용 | 조회 | RC | T-EQ01 (D05) |
| MT | `LotEligibility.Check(lotNo, materialCode, qty, at) → Eligibility{ok, reasons, alternatives(FEFO 3)}` | 조회 | DP, BT(포장재) | T-MT01 |
| DP | `DispenseQuery.IsComplete(batchID, stepID)` | 조회 | BT(`CompleteGate`) | T-DP01 |
| EQ | `EquipmentReadiness.Check(equipmentIDs, at)`, `CheckScale(scaleID, at)`, `LineClearanceValid(roomID, batchID)` | 조회 | BT, DP | T-EQ01, T-EQ02 |
| EQ | `EquipmentReservation.Reserve(ctx, tx, equipmentID, batchID, stepID)` (해제는 `StepCompleted` 정책) | 자기 테이블, **호출자 tx** (결정 2) | BT | T-EQ02 |
| HT | `HoldTimeGate.Check(batchID, stepCode, at)`, `ActiveClocks(filter)` | 조회 | BT, 화면 | T-HT01 |
| QC | `IpcCommands.RecordResult` | QC 자기 tx | LS | T-LS01 |
| DV | `DeviationQuery.OpenByBatch(ctx, tx, batchID)` (`FOR SHARE`) | 조회(잠금) | RV | T-DV02 |
| GN | `Trace.Forward / Backward` | 조회 | 화면 | T-GN01 |

### 5-1. "교차 쓰기 0" 판정 기준

- **호출자 tx를 받는 쓰기 포트**(AuditWriter, SignatureService.Sign, EquipmentReservation)는 **제공 컨텍스트의 코드가 자기 스키마에만 쓴다**. 같은 DB 트랜잭션을 공유할 뿐 호출자가 상대 테이블을 만지지 않는다 → 교차 쓰기 아님.
- **명령 포트**(StepCommands, IpcCommands)는 제공 컨텍스트가 자기 규칙·자기 tx로 실행 → 교차 쓰기 아님.
- 그 밖에 다른 애그리거트의 상태를 바꾸는 경로는 **이벤트 + 정책만** 허용(§4, 05 문서 §4).
- 전수 점검 결과는 05 문서 §7.

---

## 6. 결정 기록 (D03)

| # | 쟁점 | 결정 | 이유 | 영향 작업 |
|---|---|---|---|---|
| 1 | 포장재 소비 기록 주체 | **BT** — 포장 단계 완료 기록에서 포장재 LOT 스캔·개수 → `PackagingMaterialConsumed` | 포장재는 개수 단위, 칭량과 성격이 다름. 수량 대조(REQ-BT-011)와 한곳에 | T-GN01, T-MT01 |
| 2 | 설비 동시 사용 방지 | **BT 착수 tx 안에서 EQ `EquipmentReservation.Reserve`(호출자 tx) 동기 호출**, 조건부 UPDATE로 한 설비 한 단계만 | INV-EQ-9를 사후 탐지가 아니라 예방. 같은 tx라 보상 로직 불필요(T-EQ02 권장안 B와 동일). **ADR-008** | T-EQ02, T-BT02 |
| 3 | RV → BT 상태 변경 | **이벤트 + BT 정책** (`ReviewStarted`, `BatchReleased/Rejected`) | DV → BT 보류와 같은 방식으로 통일. 결정 시점 정합성은 RV가 BT·DV 조회 포트로 확인 | T-RV01, T-RV02 |
| 4 | 서명 의미 수 | **3종 유지**(`PERFORMED`·`VERIFIED`·`APPROVED`). RV 예외 "확인함"은 감사 기록 | C02·용어집·SRS와 일치, 규칙 단순 | T-SG01, T-RV01 |
| 5 | 레시피 애그리거트 크기 | **`MasterRecipe` 루트가 `RecipeVersion`을 포함** | INV-RC-9(EFFECTIVE 1개, 이전 버전 SUPERSEDED)를 한 애그리거트 한 tx로 | T-RC01, T-RC02 |
| 6 | 작업지시 발행 이름 | **`ISSUED` / `BatchIssued`** | "Release"가 RV 출하와 충돌(§3) | T-BT01, D04 |
| 7 | 공정 조건 판정 소유(D01 G1) | **BT** — 범위 밖이면 완료는 하고 `ProcessParameterExcursion` | 작업 문서 T-BT02 INV-BT-10과 일치 | T-BT02, T-DV01 |
| 8 | 포장재 LOT 소유(D01 G2) | **MT** — `MaterialLot` 유형 `PACKAGING` | 같은 상태·적합성 규칙 재사용, T-MT01 시드와 일치 | T-MT01 |
| 9 | IPC 다중 측정 판정(T-QC01 미결) | **MVP: 샘플 평균 1값 판정, 개별값 저장** | 작업 문서 제안 그대로 확정 | T-QC01 |
| 10 | 병렬 단계(T-BT03 미결) | **MVP 없음** — 배치당 IN_PROGRESS 단계 1개 | 순서 불변식 INV-BT-6이 단계를 직선으로 강제, 공정 흐름(01)도 직선 | T-BT03 |
| 11 | 다른 컨텍스트 기준 코드(원료 코드·설비 등급) — D05 | **RC에 사본 + 동기화 이벤트**, 재동기화용 ListAll 조회 포트 | 레시피 작성 시 MT·EQ 동기 호출 없음(사용자 결정). 제품 코드는 스냅샷으로 전달. **ADR-009** | T-RC01, T-MT01, T-EQ01 |
