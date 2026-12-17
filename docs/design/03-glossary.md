# 03 — 용어집 (유비쿼터스 언어)

| 항목 | 내용 |
|---|---|
| 목적 | 코드·화면·문서가 같은 단어를 쓰도록 한국어·영어·코드 이름·정의를 고정한다 |
| 작업 | D01 · 브랜치 `docs/D01-domain-research` |
| 근거 | C02 §6(출발점 21개), `01-process-flow.md`, `02-regulations.md`(R-xx) |
| 연관 | C02 §6(요약본 — **이 문서가 기준**), D03 도메인 모델, D04 상태 기계 |
| 상태 | **v1 동결(D08)** — D03·D04 갱신(#2·3·9·10·14·66 수정, #69·70 추가), D08 이름 통일(#9·10·19·35·44). 이후 코드 이름 변경은 ADR 필요 |

> **표기** — `코드 이름`은 Go 타입/TS 타입에 그대로 쓴다. 열거값은 `UPPER_SNAKE`.
> `🆕` = C02 §6에 없던 새 용어(코드 이름 확인 필요). `✎` = C02와 달라진 것(이유는 비고).
> 상태 열거값 중 `(D04)` 표시는 D04 상태 기계에서 최종 확정.
> **이름 대응(D08)** — 상태 타입은 `<대상>State`(Go/TS), DB 컬럼은 `state`(축이 둘 이상이면 `<축>_state`, 예 `hold_state`·`cleaning_state`), 화면은 "상태". `Status`는 쓰지 않는다. 시험 항목은 코드 `IpcTestCode` ↔ DB `test_code`.

---

## A. 레시피·배치 (ISA-88 간소 모델)

| # | 한국어 | 영어 | 코드 이름 | 정의 | 예시 | 컨텍스트 | 비고 |
|---|---|---|---|---|---|---|---|
| 1 | 마스터 레시피 | Master Recipe | `MasterRecipe` | 제품 하나를 만드는 표준 절차·조건·규격·원료 지시량. 버전 관리·승인 대상 | "PMX 500mg 정 마스터 레시피" | RC | R-16, R-21 |
| 2 | 레시피 버전 | Recipe Version | `RecipeVersion` | 마스터 레시피의 특정 판. `DRAFT → IN_REVIEW → APPROVED → EFFECTIVE → SUPERSEDED`/`RETIRED` (D04). 제품당 EFFECTIVE 1개(D03 INV-RC-9) | v3 승인본 | RC | |
| 3 | 배치 / 제어 레시피 | Batch / Control Recipe | `Batch` | 레시피 버전 하나로 실제 생산하는 단위. 생성 시 레시피를 스냅샷 | 배치 `P500-27-0001` | BT | ISA-88 Control recipe |
| 4 | 레시피 스냅샷 | Recipe Snapshot | `RecipeSnapshot` | 배치 생성 시 복사해 고정한 레시피 내용. 이후 레시피가 바뀌어도 불변 | | BT(소유), RC(공개 DTO) | 🆕 C02 §3 관계를 이름으로 |
| 5 | 단위 공정 | Unit Procedure | `UnitProcedure` | ISA-88 절차 계층의 한 단계. 칭량·혼합·과립건조·타정·코팅·포장 | "과립·건조" | RC, BT | 계층 정의 R-21(미확인) |
| 6 | 단계 | Step | `Step` | 작업자가 착수·완료하는 최소 실행 단위(Operation/Phase 간소화) | "건조", "최종 혼합" | BT | |
| 7 | 착수 | Start | `StartStep` (명령) | 단계를 `IN_PROGRESS`로 바꾸는 명령. 선행조건 게이트 통과 필요 | | BT | 명령은 명령형(C02 §4-5) |
| 8 | 완료 | Complete | `CompleteStep` (명령) | 단계를 `COMPLETED`로 바꾸는 명령. 완료 데이터(공정 조건·수율) 포함 | | BT | |
| 9 | 배치 상태 | Batch Status | `BatchState` | `CREATED`, `ISSUED`, `IN_PROGRESS`, `COMPLETED`, `UNDER_REVIEW`, `RELEASED`, `REJECTED`, `CANCELLED` (D04). 보류는 상태가 아니라 별도 축 `HoldState`(#69) | | BT | 🆕 ✎ D03: `ON_HOLD` 분리 |
| 10 | 단계 상태 | Step Status | `StepState` | `PENDING`, `READY`, `IN_PROGRESS`, `COMPLETED` (D04) | | BT | 🆕 ✎ D03: `READY` 추가 |
| 11 | 보류 | Hold | `Hold` / `BatchHeld`(이벤트) | 배치 진행을 막는 상태. 일탈·QA 판단으로 걸고 해제. 보류 중 착수 불가 | | BT | 걸고 푸는 건 BT만(C02 §4-4) |
| 12 | 공정 조건 | Process Parameter | `ProcessParameter` | 단계 수행 시 지켜야 할 조건 값과 범위(시간·온도·속도) | 급기 온도 60±5℃ | RC(정의), BT(기록) | 🆕 소유는 D03 G1 |
| 13 | 수율 | Yield | `Yield` | 단계 산출량 ÷ 이론량 ×100 | 98.2% | BT | 🆕 R-15 4.20(g) |
| 14 | 배치 번호 | Batch Number | `BatchNumber` | 배치를 식별하는 중복 없는 사람용 번호(자동 채번). 형식 `<제품코드>-<YY>-<4자리 순번>`, 제품·연도별 빈틈 없음 | `P500-27-0001` | BT | 🆕 ✎ D03 INV-BT-2 |
| 15 | 중간 제품 | Intermediate Product | `IntermediateProduct` | 단계 사이에 존재하는 미완성 제품. 칭량 원료·습식 과립물·최종 혼합물·나정·코팅정 | 나정 | BT, HT | 🆕 |
| 16 | 전자 배치 기록 | Electronic Batch Record (EBR) | `BatchRecord` | 한 배치의 모든 실행·측정·서명·예외 기록의 묶음(읽기 모델) | | RV(조회), 각 컨텍스트(원천) | 🆕 |

## B. 원료·칭량

| # | 한국어 | 영어 | 코드 이름 | 정의 | 예시 | 컨텍스트 | 비고 |
|---|---|---|---|---|---|---|---|
| 17 | 원료 | Material | `Material` | 원료 품목(마스터). 주성분·부형제·결합제·활택제·포장재 유형 | 유당수화물 | MT | 🆕 |
| 18 | 원료 LOT | Material Lot | `MaterialLot` | 입고 단위. 시험 상태·재시험일·사용기한·수량을 가짐 | `ML-2612-0042` | MT | |
| 19 | LOT 상태 | Lot Status | `LotState` | `QUARANTINE`(격리), `RELEASED`(적합), `REJECTED`(부적합), `CONSUMED`(소진). 기한 경과(`EXPIRED`)는 상태가 아니라 조회 시 계산(D04) | | MT | 🆕 R-09 |
| 20 | 재시험일 | Retest Date | `RetestDate` | 이 날 이후에는 재시험 없이 사용 불가 | 2027-01-31 | MT | R-10 |
| 21 | 사용기한 | Expiry Date | `ExpiryDate` | 이 날 이후 어떤 경우에도 사용 불가 | | MT | 🆕 |
| 22 | LOT 적합성 | Lot Eligibility | `LotEligibility` | "지금 이 LOT을 이 배치에 써도 되나"를 답하는 조회 포트. 부적합 시 사유 코드(`RETEST_DATE_PASSED` 등) | | MT(contract) | C02 §3 |
| 23 | 칭량 | Dispense | `Dispense` | 레시피 지시량만큼 원료를 저울로 계량 | | DP | |
| 24 | 칭량 지시 | Dispense Order | `DispenseOrder` | 배치 하나의 원료별 칭량 할 일 목록 | | DP | |
| 25 | 칭량 기록 | Dispense Record | `DispenseRecord` | 용기 하나의 칭량 결과(LOT·실측량·저울·칭량자·확인자) | | DP | |
| 26 | 지시량 | Target Quantity | `TargetQuantity` | 레시피 비율 × 배치 크기로 계산한 칭량 목표 | 12.500 kg | DP | 🆕 |
| 27 | 허용 오차 | Tolerance | `Tolerance` | 지시량 대비 허용 범위(±%) | ±0.5% | DP | |
| 28 | 원료 소비 | Material Consumption | `MaterialConsumed`(이벤트) | 칭량 확정으로 LOT 수량이 줄어든 사실 | | DP→MT, GN | 🆕 이벤트명은 C02 §5 |
| 29 | 저울 | Scale | `Scale` | 칭량에 쓰는 계량 설비(설비의 한 유형) | `SC-01` | EQ | 🆕 |
| 30 | 저울 일상 점검 | Scale Daily Check | `ScaleCheck` | 사용 전 표준 분동으로 하는 점검. 유효해야 칭량 가능 | | EQ | 🆕 R-08(a) |

## C. 설비·청소

| # | 한국어 | 영어 | 코드 이름 | 정의 | 예시 | 컨텍스트 | 비고 |
|---|---|---|---|---|---|---|---|
| 31 | 청소 후 유효기간 | Clean Equipment Hold Time (CEHT) | `CleanHoldTime` | **청소 완료 → 다음 사용 시작**까지 허용 시간. 넘으면 재청소 | 72h | EQ | ✎ C02는 약어를 DEHT로 잘못 적음 → CEHT로 정정. 공식 정의 R-26(미확인) |
| 32 | 사용 후 미청소 허용 시간 | Dirty Equipment Hold Time (DEHT) | `DirtyHoldTime` | **사용 종료 → 청소 시작**까지 허용 시간. 넘으면 강화 청소/재평가 | 24h | EQ | ✎ C02는 약어를 CHT로 잘못 적음 → DEHT로 정정. R-26(미확인) |
| 33 | 설비 | Equipment | `Equipment` | 혼합기·과립기·건조기·타정기·코터·포장기·저울 | `EQ-BL-01` | EQ | |
| 34 | 작업실 | Room | `Room` | 공정이 이루어지는 방. 청소 상태를 가짐 | 칭량실 1 | EQ | |
| 35 | 청소 상태 | Cleaning Status | `CleaningState` | `DIRTY`, `CLEAN`, `IN_USE` (D04 확정). 유효기간 경과는 시간으로 판정(`CLEAN`이어도 만료면 사용 불가). 정비 상태(`ACTIVE`/`OUT_OF_SERVICE`)는 별도 축, 실의 `IN_USE`는 계산 표시 | | EQ | 🆕 |
| 36 | 설비 준비 상태 | Equipment Readiness | `EquipmentReadiness` | "이 설비로 지금 착수해도 되나"를 답하는 조회 포트(청소·점검·사용 중 여부) | | EQ(contract) | C02 §3 |
| 37 | 라인 클리어런스 | Line Clearance | `LineClearance` | 포장 착수 전 이전 제품·자재·문서가 남지 않았음을 2인이 확인하는 절차·기록 | | EQ | 🆕 R-15, R-17 |
| 38 | 설비 로그북 | Equipment Logbook | `EquipmentLog` | 설비·작업실별 사용·청소·점검 이력의 시간순 조회 | | EQ | 🆕 R-15 4.31 |

## D. 보관 시간·품질·일탈

| # | 한국어 | 영어 | 코드 이름 | 정의 | 예시 | 컨텍스트 | 비고 |
|---|---|---|---|---|---|---|---|
| 39 | 보관 시간 | Hold Time | `HoldTime` | 공정 사이 중간 제품 보관 허용 시간(H1~H5) | H3 최종 혼합물 → 타정 120h | HT | R-11. 설비의 CEHT/DEHT와 다름 |
| 40 | 보관 시간 시계 | Hold Clock | `HoldClock` | 구간 하나의 시작 시각·한계·경고 임계를 가진 시계. 저장 상태 `RUNNING`, `STOPPED`, `EXCEPTION_APPROVED`; 화면의 경고·초과는 조회 시 계산(D04) | | HT | |
| 41 | 보관 시간 게이트 | Hold Gate | `HoldGate` | "다음 단계 착수 시 보관 시간 조건이 충족되나"를 답하는 조회 포트 | | HT(contract) | C02 §3 |
| 42 | 보관 시간 예외 승인 | Hold Time Exception | `HoldTimeException` | 초과된 구간에 대해 QA가 서명으로 착수를 허용한 기록(사유 필수) | | HT | 🆕 |
| 43 | 공정 중 시험 | In-Process Control (IPC) | `IpcSeries`, `IpcResult` | 공정 중 시료 측정과 규격 판정. 시리즈 = (배치, 단계, 시험 항목)의 연속 판정 단위(D03) | 타정 30분마다 10정 | QC | R-13 |
| 44 | IPC 시험 항목 | IPC Test Type | `IpcTestCode` (DB `test_code`) | `TABLET_WEIGHT`, `HARDNESS`, `THICKNESS`, `FRIABILITY`, `DISINTEGRATION`, `LOD`, `COATING_WEIGHT_GAIN` | | QC | 🆕 |
| 45 | 건조 감량 | Loss on Drying (LOD) | `IpcTestCode.LOD` | 건조 후 과립의 수분 지표(%). 건조 종료 판정에 사용 | ≤ 2.0% | QC | 🆕 |
| 46 | 규격 | Specification | `Specification` | 측정값의 판정 기준(하한·상한·목표) | 경도 8~12 kp | RC(정의), QC(판정) | 🆕 |
| 47 | 판정 | Verdict | `Verdict` | `PASS`, `FAIL` | | QC | 🆕 |
| 48 | 규격 이탈 | Excursion | `IpcExcursionDetected`(이벤트) | 연속 N회(기본 3) 규격 밖 결과가 감지된 사실 | | QC→DV | C02 §5 |
| 49 | 일탈 | Deviation | `Deviation` | 승인된 절차·규격에서 벗어난 사건. `OPEN → INVESTIGATING → CAPA → CLOSED` (D04) | | DV | R-04 |
| 50 | 중대도 | Severity | `Severity` | `MINOR`, `MAJOR`, `CRITICAL`. MAJOR 이상은 배치 보류 요청 | | DV | 🆕 |
| 51 | 근본 원인 | Root Cause | `RootCause` | 일탈 조사로 확인한 원인 | | DV | 🆕 |
| 52 | 시정·예방 조치 | CAPA (Corrective and Preventive Action) | `Capa` | 원인을 없애고 재발을 막는 조치와 완료 확인 | | DV | 🆕 |

## E. 서명·감사·검토·추적

| # | 한국어 | 영어 | 코드 이름 | 정의 | 예시 | 컨텍스트 | 비고 |
|---|---|---|---|---|---|---|---|
| 53 | 역할 | Role | `Role` | `OPERATOR`(작업자), `VERIFIER`(확인자), `QA`, `ADMIN` | | ID | 🆕 ADMIN은 업무 서명 불가(NFR-SEC-002) |
| 54 | 재인증 | Re-authentication | `Reauthenticate` | 서명 직전 비밀번호를 다시 확인하는 절차 | | ID | 🆕 R-03 |
| 55 | 전자 서명 | Electronic Signature | `Signature` | 재인증 + 의미 + 대상 기록 해시 + 서버 시각 | | SG | R-02 |
| 56 | 서명 의미 | Signature Meaning | `SignatureMeaning` | `PERFORMED`(수행), `VERIFIED`(확인), `APPROVED`(승인) | | SG | 🆕 C02 정의 안의 값을 타입으로 |
| 57 | 감사 추적 | Audit Trail | `AuditTrail` | 누가·언제·무엇을·왜 했는지의 시간순 기록. 수정·삭제 불가 | | AU | R-01 |
| 58 | 감사 항목 | Audit Entry | `AuditEntry` | 감사 원장의 한 행(행위·대상·이전값·이후값·사유·해시) | | AU | |
| 59 | 해시 체인 | Hash Chain | `HashChain` | 각 감사 항목이 이전 항목 해시를 포함해 위변조를 탐지하는 구조 | | AU | 🆕 |
| 60 | 차단 | Blocked | 행위 접미사 `.BLOCKED` | 규칙 위반으로 거부된 명령. 업무 변경 없이 사유만 감사 기록 | `dispensing.scan.BLOCKED` | 전체 → AU | 🆕 C01 §2-6 |
| 61 | 정정 | Correction | `Correction` | 잘못된 입력을 원값을 남긴 채 새 값 + 사유로 바로잡는 기록 | | 전체 → AU | 🆕 R-15 4.9 |
| 62 | 예외 기반 검토 | Review by Exception | `ReviewByException` | 정상 기록은 요약만, 예외(일탈·차단·수기 입력·경고·예외 승인·정정)만 검토 대상으로 | | RV | R-15 4.20 Note |
| 63 | 배치 기록 검토 | Batch Review | `BatchReview` | 배치 하나의 예외 검토 진행과 결과 | | RV | |
| 64 | 출하 승인 | Release | `Release` / `BatchReleased`(이벤트) | QA가 배치 사용 가능을 판정. 거부는 `BatchRejected` | | RV | R-14 §15, R-18 |
| 65 | 계보 | Genealogy | `GenealogyLink` | 원료 LOT ↔ 배치 ↔ 포장 LOT 연결(그래프의 간선) | | GN | |
| 66 | 포장 LOT | Packaging Lot | `PackagingLot` | 포장 단계에서 만들어진 완제품 단위. 번호 `<batch_no>-P<n>` (D03 INV-BT-18) | `P500-27-0001-P1` | BT(생성), GN | 🆕 |
| 67 | 부패 방지 계층 | Anti-Corruption Layer (ACL) | (패키지 `internal/linesim`) | 외부 시스템 형식을 도메인 명령으로 번역해 도메인을 보호하는 경계 | LineSim 이벤트 → `StartStep` | LS | 🆕 |
| 68 | ALCOA+ | ALCOA+ | — (개념) | 귀속성·판독성·동시성·원본성·정확성(ALCOA, R-19 ✅) + 완전·일관·지속·가용(+, R-20 미확인) | | 전체 | 🆕 |
| 69 | 보류 상태 | Hold State | `HoldState` | 배치 진행 가능 여부 축. `NONE`, `ON_HOLD`. 열린 보류 사유(`BatchHold`)가 하나라도 있으면 `ON_HOLD`. 보관 시간(`HoldTime`)·설비 보관 시간(CEHT/DEHT)과 다른 말 | 일탈 DEV-27-0003으로 `ON_HOLD` | BT | 🆕 D03 |
| 70 | 작업지시 발행 | Issue (Batch Issue) | `IssueBatch` / `BatchIssued`(이벤트) | 생성된 배치를 현장에 내려 첫 단계를 `READY`로 만드는 것. QA 출하 승인(`Release`, #64)과 구분하려고 "Release"를 쓰지 않음 | | BT | 🆕 D03 (이전 `RELEASED_TO_FLOOR`) |

> 합계 70개 (완료 조건 40개 이상, D03에서 #69·#70 추가). C02 §6의 21개는 모두 포함(#1·2·3·5·6·7·8·11·18·20·23·27·31·32·39·43·49·55·57·62·64·65).

---

## F. C02 §6 대비 바뀐 점

| 용어 | C02 §6 | 여기 | 이유 |
|---|---|---|---|
| 청소 유효기간 `CleanHoldTime` | 정의 "청소 후 다음 사용까지", 약어 **DEHT** | 약어 **CEHT** | DEHT = Dirty Equipment Hold Time(사용 후 청소까지)이 통용 의미. 정의는 맞고 약어만 뒤바뀜 (R-26, 원문 미확인) |
| 사용 후 미청소 허용 `DirtyHoldTime` | 약어 **CHT** | 약어 **DEHT** | 위와 같은 이유. CHT는 보통 Clean Hold Time을 가리켜 혼동됨 |

> C02 §6은 같은 작업에서 위와 같이 정정했고, 상세 정의는 이 문서를 기준으로 한다는 안내를 붙였다.
