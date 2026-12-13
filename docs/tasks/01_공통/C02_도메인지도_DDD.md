# C02 — 도메인 지도 (Bounded Context · Context Map · 유비쿼터스 언어)

> 1주차 D03에서 이 초안을 검토·확정한다. 확정본과 다르면 확정본이 우선.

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
| BT | 배치실행 | 배치(제어 레시피) 생성, 단계 착수·완료, 순서 강제, 보류 | Batch(+Step) | `batch` |
| MT | 원료 | 원료 LOT, 시험 상태, 재시험일·사용기한, 수량 | MaterialLot | `material` |
| DP | 칭량 | 칭량 지시, 저울 값, 허용 오차 판정, 원료 소비 | DispenseOrder(+DispenseRecord) | `dispensing` |
| EQ | 설비청소 | 설비·실·저울 마스터, 청소 상태·유효기간, 저울 점검, 라인 클리어런스 | Equipment, Room | `equipment` |
| HT | 보관시간 | 중간 제품 보관 시간 시계, 경고·초과 판정, QA 예외 승인 | HoldClock | `holdtime` |
| QC | 품질IPC | IPC 계획, 측정값 입력, 규격 판정, 연속 이탈 감지 | IpcSession(+IpcResult) | `quality` |
| DV | 일탈 | 일탈 생성·조사·CAPA·종결 | Deviation | `deviation` |
| GN | 계보 | 원료 LOT → 배치 → 포장 LOT 연결, 정·역추적 | GenealogyLink (그래프) | `genealogy` |
| LS | LineSim연동 | 외부 시뮬레이터 이벤트를 도메인 명령으로 번역(ACL) | — | `linesim` (수신 로그) |
| RV | 검토출하 | 예외 기반 배치 기록 검토, 출하 승인/거부 | BatchReview | `review` |

## 3. 컨텍스트 맵 (누가 누구에게 기대는가)

```mermaid
flowchart LR
    RC["RC 레시피"] -- "RecipeVersion 조회(공개 언어)" --> BT["BT 배치실행"]
    EQ["EQ 설비청소"] -- "EquipmentReadiness 조회" --> BT
    HT["HT 보관시간"] -- "HoldGate 조회" --> BT
    BT -- "StepCompleted 이벤트" --> HT
    MT["MT 원료"] -- "LotEligibility 조회" --> DP["DP 칭량"]
    DP -- "MaterialConsumed 이벤트" --> MT
    DP -- "DispenseCompleted 이벤트" --> BT
    QC["QC 품질IPC"] -- "IpcExcursionDetected 이벤트" --> DV["DV 일탈"]
    HT -- "HoldTimeExceeded 이벤트" --> DV
    DV -- "BatchHoldRequested / Released 이벤트" --> BT
    DP & BT -- "소비·산출 이벤트" --> GN["GN 계보"]
    LS["LS LineSim(ACL)"] -- "번역된 명령" --> BT & QC
    BT & DV & QC & HT & DP --> RV["RV 검토출하(읽기 모델)"]
    SG["SG 전자서명"] -. "서명 서비스" .-> RC & BT & DV & RV & HT
    AU["AU 감사"] -. "공유 커널: AuditWriter 포트" .-> ALL["모든 컨텍스트"]
```

### 관계 유형
| 관계 | 유형 | 설명 |
|---|---|---|
| RC → BT | 공개 언어(Published Language) | BT는 배치 생성 시 승인된 레시피 버전을 **스냅샷으로 복사**한다. 이후 레시피가 바뀌어도 배치는 영향 없음 |
| EQ/HT/MT → BT/DP | 고객-공급자 | 하류(BT/DP)가 필요한 조회 포트를 상류가 제공 |
| LS → BT/QC | 부패 방지 계층(ACL) | 외부 이벤트 형식이 도메인 안으로 새지 않게 번역 |
| AU, SG | 공유 커널 / 오픈 호스트 | 모든 컨텍스트가 같은 인터페이스로 사용 |
| RV | 순응자(Conformist) 읽기 모델 | 다른 컨텍스트 이벤트를 구독해 검토용 프로젝션을 만든다 |

## 4. 컨텍스트 간 통신 규칙 (어기면 리뷰에서 반려)

1. **동기 조회** — 상대 컨텍스트의 `contract/` 패키지(제공 포트·공개 DTO·이벤트 타입)만 import. 상대의 `domain`·`app`·`adapter`·루트 패키지 import 금지 — `internal/archtest`가 강제 (S01 §5).
2. **비동기 사실 전달** — 도메인 이벤트를 같은 트랜잭션에서 `platform.outbox`에 쓰고, 디스패처가 구독자에게 전달. 구독자는 **멱등** 처리(`platform.inbox_dedup`).
3. **교차 스키마 외래키 금지** — 다른 컨텍스트 엔티티는 ID(UUID)만 저장. 무결성은 애플리케이션 규칙과 시험으로 보장.
4. **명령은 소유 컨텍스트에서만** — 예: 배치 보류는 DV가 직접 `batch.batch`를 바꾸지 않고 `BatchHoldRequested` 이벤트 → BT가 자기 규칙으로 보류.
5. **이벤트 이름은 과거형 사실** — `StepCompleted`, `DeviationRaised`. 명령은 명령형 — `StartStep`, `RaiseDeviation`.

## 5. 도메인 이벤트 카탈로그 (초안)

| 이벤트 | 발행 | 구독 | 주요 필드 |
|---|---|---|---|
| RecipeVersionApproved | RC | (BT 조회용 캐시) | recipe_id, version, approved_by |
| BatchCreated | BT | GN, RV | batch_id, recipe_version_id, product_code |
| StepStarted / StepCompleted | BT | HT, GN, RV | batch_id, step_id, step_code, at |
| BatchHeld / BatchHoldReleased | BT | RV | batch_id, reason, deviation_id |
| BatchCompleted | BT | RV | batch_id |
| DispenseCompleted | DP | BT, GN | batch_id, step_id, lot_id, qty |
| MaterialConsumed | DP | MT, GN | lot_id, qty, batch_id |
| HoldTimeWarning / HoldTimeExceeded | HT | DV, RV, (SSE) | batch_id, from_step, remaining |
| HoldTimeExceptionApproved | HT | RV | batch_id, approver, signature_id |
| IpcResultRecorded | QC | RV | batch_id, test, value, verdict |
| IpcExcursionDetected | QC | DV | batch_id, test, consecutive_count |
| DeviationRaised / DeviationClosed | DV | BT, RV | deviation_id, batch_id, severity |
| BatchHoldRequested / BatchHoldReleaseRequested | DV | BT | batch_id, deviation_id |
| PackagingLotProduced | BT | GN | batch_id, packaging_lot_id |
| BatchReleased / BatchRejected | RV | GN | batch_id, decision, signature_id |

## 6. 유비쿼터스 언어 (코드·화면·문서 모두 같은 단어)

> 요약본이다. 전체 용어(68개)·열거값·예시는 `docs/design/03-glossary.md`(D01)가 기준이며, 충돌하면 그 문서를 따른다.

| 한국어 | 코드 이름 | 정의 |
|---|---|---|
| 마스터 레시피 | MasterRecipe | 제품 하나를 만드는 표준 절차·조건·규격. 버전 관리·승인 대상 |
| 레시피 버전 | RecipeVersion | 마스터 레시피의 특정 승인본 |
| 배치 / 제어 레시피 | Batch | 레시피 버전 하나로 실제 생산하는 단위. 생성 시 레시피를 스냅샷 |
| 단위 공정 | UnitProcedure | ISA-88. 칭량·혼합·과립·건조·타정·코팅·포장 |
| 단계 | Step (Operation/Phase 간소화) | 작업자가 착수·완료하는 최소 실행 단위 |
| 착수 / 완료 | Start / Complete | 단계 상태 전이 명령 |
| 보류 | Hold | 배치 진행을 막는 상태. 일탈·QA 판단으로 걸고 해제 |
| 원료 LOT | MaterialLot | 입고 단위. 시험 상태·재시험일·사용기한을 가짐 |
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
