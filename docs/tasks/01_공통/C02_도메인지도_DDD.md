# C02 — 도메인 지도 (Bounded Context · Context Map · 유비쿼터스 언어)

> **D03 확정 반영(v1).** 상세 기준: `docs/design/04-context-map.md`(경계·이벤트·포트·결정), `docs/design/05-domain-model.md`(애그리거트·불변식·정책). 이 문서는 요약본이며, 다르면 design 문서가 우선.

## 1. 하위 도메인 분류

| 분류 | 의미 | 컨텍스트 |
|---|---|---|
| **핵심(Core)** | 이 프로젝트가 증명하려는 것. 가장 공들여 모델링 | BT 배치실행, HT 보관시간, DV 일탈, RV 검토출하, DP 칭량 |
| **지원(Supporting)** | 핵심을 위해 필요하지만 업계에 흔한 것 | RC 레시피, MT 원료, EQ 설비청소, QC 품질IPC, GN 계보, LS LineSim연동 |
| **일반(Generic)** | 어디서나 같은 것. 단순하게 | ID 식별인증, SG 전자서명, AU 감사, PL 플랫폼 |

## 2. 컨텍스트 목록

| 코드 | 이름 | 책임 (한 줄) | 소유 애그리거트 | DB 스키마 |
|---|---|---|---|---|
| PL | 플랫폼 | 트랜잭션, outbox, 멱등성 키, 시계, 에러 모델 | — | `platform` |
| AU | 감사 | 추가만 가능한 감사 원장, 해시 체인, 검증 | AuditEntry | `audit` |
| ID | 식별인증 | 사용자, 역할, 로그인 세션, 재인증 | User, Session | `identity` |
| SG | 전자서명 | 서명 의미(수행·확인·승인)와 대상 바인딩 | Signature | `signature` |
| RC | 레시피 | 마스터 레시피 작성·버전·승인·유효화 | MasterRecipe(+RecipeVersion) | `recipe` |
| BT | 배치실행 | 배치(제어 레시피) 생성·작업지시 발행, 단계 착수·완료, 순서·게이트, 보류, 포장 LOT·포장재 기록 | Batch(+Step, BatchHold) | `batch` |
| MT | 원료 | 원료·포장재 LOT, 시험 상태, 재시험일·사용기한, 수량, 사용 가능 판정 | MaterialLot(kind RAW·PACKAGING) | `material` |
| DP | 칭량 | 칭량 지시, 저울 값, 허용 오차 판정, 원료 소비 | DispenseOrder(+DispenseRecord) | `dispensing` |
| EQ | 설비청소 | 설비·실·저울 마스터, 청소 상태·유효기간, 저울 점검, 사용 예약, 라인 클리어런스 | Equipment, Room, LineClearance | `equipment` |
| HT | 보관시간 | 중간 제품 보관 시간 시계, 경고·초과 판정, QA 예외 승인 | HoldClock | `holdtime` |
| QC | 품질IPC | IPC 측정값 입력, 규격 판정, 연속 이탈 감지 | IpcSeries(+IpcResult) | `quality` |
| DV | 일탈 | 일탈 생성·조사·CAPA·종결, 보류·해제 요청 | Deviation(+Capa) | `deviation` |
| GN | 계보 | 원료 LOT → 배치 → 포장 LOT 연결, 정·역추적 | GenealogyLink (그래프) | `genealogy` |
| LS | LineSim연동 | 외부 시뮬레이터 이벤트를 도메인 명령으로 번역(ACL) | — | `linesim` (수신 로그) |
| RV | 검토출하 | 예외 기반 배치 기록 검토, 출하 승인/거부 결정 | BatchReview(+ReviewException) | `review` |

## 3. 컨텍스트 맵 (누가 누구에게 기대는가)

```mermaid
flowchart LR
    RC["RC 레시피"] -- "RecipeCatalog(공개 언어)" --> BT["BT 배치실행"]
    EQ["EQ 설비청소"] -- "EquipmentReadiness · EquipmentReservation(호출자 tx)" --> BT
    HT["HT 보관시간"] -- "HoldTimeGate" --> BT
    DP["DP 칭량"] -- "DispenseStatus(완료 게이트)" --> BT
    MT["MT 원료"] -- "LotEligibility" --> DP
    BT -- "StepState · IpcSpecs" --> QC["QC 품질IPC"]
    BT -- "BatchStatus · HoldState" --> RV["RV 검토출하"]
    DV["DV 일탈"] -- "OpenByBatch" --> RV
    BT -. "StepStarted/Completed" .-> HT & EQ
    DP -. "MaterialConsumed" .-> MT
    BT -. "PackagingMaterialConsumed" .-> MT
    QC -. "IpcExcursionDetected" .-> DV
    HT -. "HoldTimeExceeded" .-> DV
    BT -. "ProcessParameterExcursion" .-> DV
    DV -. "BatchHoldRequested / ReleaseRequested" .-> BT
    RV -. "ReviewStarted · BatchReleased/Rejected" .-> BT
    DP & BT & RV -. "소비·산출·결정 이벤트" .-> GN["GN 계보"]
    MT & EQ -. "Material·EquipmentClass 등록/변경(사본)" .-> RC
    LS["LS LineSim(ACL)"] -- "StepCommands · IpcCommands" --> BT & QC
    SG["SG 전자서명"] == "SignatureService(호출자 tx)" ==> ALL["업무 컨텍스트"]
    AU["AU 감사"] == "AuditWriter(호출자 tx)" ==> ALL
```
실선 = 동기 contract 포트, 점선 = 이벤트(outbox → inbox), 굵은 선 = 공유 커널. 전체 맵은 `docs/design/04-context-map.md` §2.

### 관계 유형
| 관계 | 유형 | 설명 |
|---|---|---|
| RC → BT | 공개 언어(Published Language) | BT는 배치 생성 시 승인된 레시피 버전을 **스냅샷으로 복사**한다. 이후 레시피가 바뀌어도 배치는 영향 없음 |
| EQ/HT/DP/MT → BT/DP | 고객-공급자 | 하류(BT/DP)가 정의한 게이트에 상류 contract 구현을 꽂음. EQ 예약만 호출자 tx 쓰기 포트(D03 결정 2) |
| LS → BT/QC | 부패 방지 계층(ACL) | 외부 이벤트 형식이 도메인 안으로 새지 않게 번역, BT `StepCommands`·QC `IpcCommands` contract 명령 포트만 호출 |
| AU, SG | 공유 커널 / 오픈 호스트 | 모든 컨텍스트가 같은 인터페이스로 사용 |
| RV | 순응자(Conformist) 읽기 모델 + 결정 | 다른 컨텍스트 이벤트를 구독해 검토용 프로젝션을 만들고, 결정은 `ReviewStarted`·`BatchReleased/Rejected` 이벤트로 BT에 전달(D03 결정 3) |

## 4. 컨텍스트 간 통신 규칙 (어기면 리뷰에서 반려)

1. **동기 조회** — 상대 컨텍스트의 `contract/` 패키지(제공 포트·공개 DTO·이벤트 타입)만 import. 상대의 `domain`·`app`·`adapter`·루트 패키지 import 금지 — `internal/archtest`가 강제 (S01 §5).
2. **비동기 사실 전달** — 도메인 이벤트를 같은 트랜잭션에서 `platform.outbox`에 쓰고, 디스패처가 구독자에게 전달. 구독자는 **멱등** 처리(`platform.inbox_dedup`).
3. **교차 스키마 외래키 금지** — 다른 컨텍스트 엔티티는 ID(UUID)만 저장. 무결성은 애플리케이션 규칙과 시험으로 보장.
4. **명령은 소유 컨텍스트에서만** — 예: 배치 보류는 DV가 직접 `batch.batch`를 바꾸지 않고 `BatchHoldRequested` 이벤트 → BT가 자기 규칙으로 보류.
5. **이벤트 이름은 과거형 사실** — `StepCompleted`, `DeviationRaised`. 명령은 명령형 — `StartStep`, `RaiseDeviation`.

## 5. 도메인 이벤트 카탈로그 (D03 확정 — 필드·작업 연결은 `docs/design/04-context-map.md` §4)

| 이벤트 | 발행 | 구독 | 주요 필드 |
|---|---|---|---|
| RecipeVersionApproved / RecipeVersionMadeEffective | RC | (RV 표시) | recipe_id, version, signature_id |
| BatchCreated | BT | DP, GN, RV | batch_id, batch_no, recipe_version_id, product_code |
| BatchIssued | BT | RV | batch_id, issued_by |
| BatchCancelled | BT | DP, RV | batch_id, reason |
| StepStarted | BT | HT, GN, RV | batch_id, step_id, step_code, equipment_id, at |
| StepCompleted | BT | HT, EQ, GN, RV | batch_id, step_id, step_code, at, yield |
| ProcessParameterExcursion | BT | DV, RV | batch_id, step_id, param_code, value |
| BatchCompleted | BT | RV | batch_id |
| BatchHeld / BatchHoldReleased | BT | RV, GN | batch_id, deviation_id, reason |
| PackagingLotProduced | BT | GN | batch_id, packaging_lot_no, qty |
| PackagingMaterialConsumed | BT | MT, GN | batch_id, material_lot_id, qty |
| MaterialRegistered / MaterialUpdated | MT | RC(사본) | code, name, type, uom, active, version |
| EquipmentClassRegistered / EquipmentClassUpdated | EQ | RC(사본) | class, name, active, version |
| MaterialLotReleased / MaterialLotRejected | MT | (RV 표시) | lot_id |
| MaterialConsumed | DP | MT, GN | lot_id, qty, uom, batch_id |
| DispenseCompleted | DP | RV | batch_id, step_id |
| HoldTimeWarning / HoldTimeExceeded | HT | DV(Exceeded), RV, (SSE) | batch_id, clock_id, deadline |
| HoldTimeExceptionApproved | HT | RV | batch_id, clock_id, deviation_id, signature_id |
| DirtyHoldExceeded | EQ | RV | equipment_id, last_batch_id |
| IpcResultRecorded | QC | RV | batch_id, test_code, value, verdict |
| IpcExcursionDetected | QC | DV | batch_id, test_code, consecutive_count, result_ids |
| DeviationRaised / DeviationInvestigationStarted / DeviationClosed | DV | RV | deviation_id, batch_id, severity |
| BatchHoldRequested / BatchHoldReleaseRequested | DV | BT | batch_id, deviation_id |
| ReviewStarted | RV | BT | batch_id, review_id |
| BatchReleased / BatchRejected | RV | BT, GN | batch_id, decision, signature_id |

## 6. 유비쿼터스 언어 (코드·화면·문서 모두 같은 단어)

> 요약본이다. 전체 용어(70개)·열거값·예시는 `docs/design/03-glossary.md`(D01)가 기준이며, 충돌하면 그 문서를 따른다.

| 한국어 | 코드 이름 | 정의 |
|---|---|---|
| 마스터 레시피 | MasterRecipe | 제품 하나를 만드는 표준 절차·조건·규격. 버전 관리·승인 대상 |
| 레시피 버전 | RecipeVersion | 마스터 레시피의 특정 승인본 |
| 배치 / 제어 레시피 | Batch | 레시피 버전 하나로 실제 생산하는 단위. 생성 시 레시피를 스냅샷 |
| 단위 공정 | UnitProcedure | ISA-88. 칭량·혼합·과립·건조·타정·코팅·포장 |
| 단계 | Step (Operation/Phase 간소화) | 작업자가 착수·완료하는 최소 실행 단위 |
| 작업지시 발행 | Issue (`BatchIssued`) | 생성된 배치를 현장에 내림. "Release"(출하 승인)와 구분 |
| 착수 / 완료 | Start / Complete | 단계 상태 전이 명령 |
| 보류 | Hold (`HoldState` NONE·ON_HOLD) | 배치 진행을 막는 별도 상태 축. 일탈·QA 판단으로 걸고 해제. 보관 시간(HoldTime)과 다른 말 |
| 원료 LOT | MaterialLot | 입고 단위(원료·포장재). 시험 상태·재시험일·사용기한을 가짐 |
| 포장 LOT | PackagingLot | 포장 공정 산출 완제품 단위 `<batch_no>-P<n>`. MaterialLot과 다른 말 |
| 재시험일 | RetestDate | 이 날 이후 재시험 없이 사용 불가 |
| 칭량 | Dispense | 레시피 지시량만큼 원료를 저울로 계량 |
| 허용 오차 | Tolerance | 지시량 대비 ±% 범위 |
| 청소 유효기간 | CleanHoldTime | 청소 완료 후 다음 사용 시작까지 허용 시간 (CEHT, Clean Equipment Hold Time) |
| 사용 후 미청소 허용 | DirtyHoldTime | 사용 종료 후 청소 시작까지 허용 시간 (DEHT, Dirty Equipment Hold Time) |
| 보관 시간 | HoldTime | 공정 사이 중간 제품 보관 허용 시간 |
| 공정 중 시험 | IPC | In-Process Control. 무게·경도·두께·마손도 |
| 일탈 | Deviation | 승인된 절차·규격에서 벗어난 사건 |
| 전자 서명 | Signature | 재인증 + 의미(PERFORMED/VERIFIED/APPROVED) + 대상 해시 |
| 감사 추적 | AuditTrail | 누가·언제·무엇을·왜. 수정·삭제 불가 |
| 예외 기반 검토 | Review by Exception | 정상 기록은 요약만, 예외(일탈·차단·수기 수정·경고)만 검토 대상으로 |
| 출하 승인 | Release | QA가 배치 사용 가능을 판정 |
| 계보 | Genealogy | 원료 LOT ↔ 배치 ↔ 포장 LOT 연결 |
