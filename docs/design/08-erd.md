# 08 — ERD (컨텍스트별 스키마)

| 항목 | 내용 |
|---|---|
| 목적 | 스키마 15개·테이블 51개의 컬럼·타입·NULL·기본값·제약·인덱스를 확정. 각 구현 작업의 "DB" 칸은 이 문서의 부분집합 |
| 작업 | D05 · 브랜치 `docs/D05-erd` |
| 근거 | D05 초안, C03 §4 DB 규칙, `05-domain-model.md`(애그리거트·불변식), `06-state-machines.md`(상태값), `07-error-codes.md`, 작업 문서 T-* §DB |
| 연관 | `db/migrations/NNNN_<ctx>_*.up.sql`(각 작업), D06 ADR(마이그레이션 도구·UUID), T-AU02(권한) |
| 상태 | v1 동결(D08, 2026-12-17). 이후 변경은 마이그레이션 + 이 문서 갱신 |

---

## 0. 공통 규칙

### 0-1. 표기
- 타입: `uuid`, `text`, `int`, `bigint`, `smallint`, `numeric`(수량은 `numeric(18,6)`), `bool`, `date`, `timestamptz`, `jsonb`, `bytea`, `uuid[]`, `numeric[]`
- NULL 열: `N` = NOT NULL, `Y` = NULL 허용
- `→ ctx.table` = 다른 컨텍스트의 ID를 **값으로만** 저장(FK 없음). `FK` = 같은 스키마 안 외래키
- 모든 애그리거트 루트: `version int not null default 1` (낙관적 잠금, `WHERE id=$1 AND version=$2`)
- 기본키 `uuid`(v7, 앱에서 생성 — ADR-002), 시각은 `Clock.Now()`(UTC)가 넣는다(INV-PL-4) — DB `default now()`는 쓰지 않는다

### 0-2. D05 결정

| # | 쟁점 | 결정 | 이유 |
|---|---|---|---|
| 1 | 상태 컬럼 이름 | **`state`로 통일**, 두 번째 축은 `hold_state`·`cleaning_state`·`service_state` | C03 §4 규칙, CHECK 점검 스크립트 하나로 검사 |
| 2 | 다른 컨텍스트 기준 코드(원료 코드·설비 등급) | **사용하는 쪽에 사본 테이블 + 동기화 이벤트**: MT·EQ가 마스터 변경 시 `MaterialRegistered/Updated`, `EquipmentClassRegistered/Updated` 발행 → RC가 `recipe.material_ref`, `recipe.equipment_class_ref` 갱신. 레시피 저장·제출 시 RC는 자기 사본만 조회 | RC가 MT·EQ를 동기 호출하지 않음(사용자 결정). 제품 코드는 RC 소유, BT는 레시피 스냅샷으로 받으므로 동기화 불필요 |
| 3 | 교차 스키마 쓰기 강제 | **DB 역할 `mes_app` 하나** + archtest **R8**: `internal/<ctx>/adapter/postgres`의 SQL은 자기 스키마만 참조 | 호출자 tx 참여 포트(감사·서명·설비 예약)와 역할 전환이 충돌하지 않음 |
| 4 | 운영 테이블 보존 | `platform.outbox`(전달 완료)·`platform.inbox_dedup` **30일 후 삭제**, `platform.idempotency_key` **24시간 후 삭제**. 감사·서명·`batch_event`·업무 기록은 **영구**(삭제 기능 없음, NFR-REL-002) | 전달용 테이블만 정리. 업무 기록과 사실의 원본은 `batch_event`·감사 |

**결정 2 세부 — 사본 동기화 규칙**
- 이벤트 payload에 원본 `version` 포함. 사본은 `source_version`보다 큰 이벤트만 반영(순서 뒤바뀜 방어), 같은 이벤트 중복은 inbox로 무해.
- 원본 삭제 없음 → 비활성화(`active=false`) 이벤트. 비활성 코드는 **새 레시피 저장·제출 시** 거부(`RC_UNKNOWN_MATERIAL`, `RC_UNKNOWN_EQUIPMENT_CLASS`), 이미 승인된 레시피와 배치 스냅샷은 영향 없음.
- 초기 적재·복구: MT·EQ의 마스터 등록은 **앱 명령(시드 포함)으로만** 하므로 항상 이벤트가 나간다. outbox가 30일 후 정리되므로 사본 전체 재구축이 필요하면 관리 명령 `recipe-ref resync`가 MT `MaterialCatalog.ListAll`·EQ `EquipmentClassCatalog.ListAll`(contract 조회, 재동기화 전용)을 한 번 호출한다.
- 실제 칭량 시점에는 MT `LotEligibility`가 원료 코드를 다시 확인하므로(`WRONG_MATERIAL`) 사본이 늦어도 잘못된 원료 사용은 없다.

### 0-3. 권한 (T-PL01, T-AU02)

| 역할 | 권한 |
|---|---|
| `mes_migrator` | DDL 전부 (마이그레이션 전용) |
| `mes_app` | 업무 스키마 SELECT·INSERT·UPDATE. **DELETE는 `platform.*`와 DRAFT 레시피 자식 테이블만** |
| `mes_app` on `audit.*`, `signature.signature`, `batch.batch_event` | INSERT·SELECT만 (UPDATE·DELETE·TRUNCATE REVOKE) + append-only 트리거 (INV-AU-8, -9) |

---

## 1. platform (PL)

```mermaid
erDiagram
    outbox { uuid id PK  text event_type  jsonb payload  timestamptz published_at }
    inbox_dedup { text consumer PK  uuid event_id PK }
    idempotency_key { text key PK  uuid actor_id PK  text state }
```

**platform.outbox**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | = 이벤트 ID (구독자 inbox 키) |
| aggregate_type | text | N | | 예 `Batch` |
| aggregate_id | uuid | N | | |
| event_type | text | N | | 예 `StepCompleted` |
| payload | jsonb | N | | 이벤트 본문(`schema_version` 포함) |
| occurred_at | timestamptz | N | | |
| published_at | timestamptz | Y | | null = 미전달 |
| attempts | int | N | default 0, check ≥ 0 | |
| last_error | text | Y | | |
| dead | bool | N | default false | 재시도 한도 초과 |

인덱스: `(occurred_at) WHERE published_at IS NULL AND NOT dead` (디스패처), `(published_at) WHERE published_at IS NOT NULL` (30일 정리)

**platform.inbox_dedup** — PK `(consumer, event_id)`, `processed_at timestamptz N`. 인덱스 `(processed_at)` (30일 정리)

**platform.idempotency_key**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| key | text | N | PK(key, actor_id) | `Idempotency-Key` 헤더 |
| actor_id | uuid | N | | → identity.app_user |
| request_hash | bytea | N | | 본문 SHA-256 (다르면 `PL_IDEMPOTENCY_KEY_REUSED`) |
| state | text | N | check in (`IN_PROGRESS`,`DONE`) | `IN_PROGRESS`면 `PL_REQUEST_IN_PROGRESS` |
| status_code | int | Y | | DONE일 때 |
| response | jsonb | Y | | DONE일 때 재생할 응답 |
| created_at | timestamptz | N | | 인덱스 (24시간 정리) |

---

## 2. audit (AU)

```mermaid
erDiagram
    chain_head ||--|| audit_entry : "last_seq"
    audit_entry { bigint seq PK  text action  text entity_type  text entity_id  uuid batch_id  bytea prev_hash  bytea hash }
    chain_checkpoint { bigint seq PK  bytea hash  bigint row_count }
    chain_head { smallint id PK  bigint last_seq  bytea last_hash }
```

**audit.audit_entry** (append-only 트리거)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| seq | bigint | N | PK, check ≥ 0 | 빈틈 없이 증가(`chain_head` 잠금으로 직렬화). genesis = 0 |
| occurred_at | timestamptz | N | | 서버 시각 |
| actor_id | uuid | N | | 사용자 또는 `system` 고정 ID |
| actor_role | text | Y | | 행위 당시 역할 |
| context | text | N | | `batch`, `recipe` … |
| action | text | N | | `batch.step.started`, `*.BLOCKED` |
| entity_type | text | N | | |
| entity_id | text | N | | |
| batch_id | uuid | Y | | 배치 관련 행위(RV 수집용) |
| before | jsonb | Y | | |
| after | jsonb | Y | | BLOCKED면 `blockReasons` |
| reason | text | Y | | 사유 필수 action은 앱이 강제(INV-AU-4) |
| request_id | text | Y | | |
| cause_event_id | uuid | Y | | 정책(system) 행위의 원인 이벤트 |
| prev_hash | bytea | N | length = 32 | |
| hash | bytea | N | length = 32 | SHA-256(prev_hash ‖ canonical_json) |

인덱스: `(entity_type, entity_id, seq)`, `(occurred_at)`, `(action)`, `(batch_id, seq) WHERE batch_id IS NOT NULL`

**audit.chain_head** — `id smallint PK check (id = 1)`, `last_seq bigint N`, `last_hash bytea N`. 쓰기 tx가 `SELECT … FOR UPDATE`로 잠가 seq·해시 직렬화(INV-AU-3). 업데이트되는 유일한 audit 테이블(트리거 예외, `mes_app` UPDATE 허용은 이 테이블만).

**audit.chain_checkpoint** — `seq bigint PK`, `hash bytea N`, `row_count bigint N`, `created_at timestamptz N`, `exported_path text Y` (INV-AU-7)

---

## 3. identity (ID)

```mermaid
erDiagram
    app_user ||--o{ user_role : has
    app_user ||--o{ session : opens
    app_user { uuid id PK  text login_id UK  text state  int failed_count  timestamptz locked_until }
    user_role { uuid user_id PK,FK  text role PK }
    session { bytea id PK  uuid user_id FK  timestamptz last_seen_at  timestamptz revoked_at }
```

**identity.app_user** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| login_id | text | N | **unique** | 재사용 금지(행 삭제 없음 — INV-ID-4) |
| display_name | text | N | | |
| password_hash | text | N | | argon2id |
| state | text | N | check in (`ACTIVE`,`DISABLED`), default `ACTIVE` | |
| failed_count | int | N | default 0, check ≥ 0 | |
| locked_until | timestamptz | Y | | 잠금은 계산(now < locked_until) |
| disabled_at / disabled_reason | timestamptz / text | Y | check (state='DISABLED') = (disabled_at is not null) | |
| created_at / created_by | timestamptz / uuid | N / Y | | |
| version | int | N | default 1 | |

**identity.user_role** — PK `(user_id, role)`, `user_id FK → app_user`, `role text check in ('OPERATOR','VERIFIER','QA','ADMIN')`, `granted_at timestamptz N`, `granted_by uuid N`

**identity.session** — `id bytea PK`(토큰 해시), `user_id uuid N FK`, `created_at`, `last_seen_at`, `expires_at`(절대 만료) `timestamptz N`, `revoked_at timestamptz Y`. 인덱스 `(user_id)`

---

## 4. signature (SG)

```mermaid
erDiagram
    signature |o--o| signature : "related_sig_id"
    signature { uuid id PK  uuid signer_id  text meaning  text target_type  text target_id  bytea target_hash }
```

**signature.signature** (append-only 트리거)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| signer_id | uuid | N | | → identity.app_user |
| signer_name | text | N | | 서명 당시 이름(Part 11 §11.50) |
| meaning | text | N | check in (`PERFORMED`,`VERIFIED`,`APPROVED`) | INV-SG-1 |
| display_meaning | text | N | | 화면 문구 "출하 승인" 등 |
| reason | text | Y | | |
| target_type | text | N | | 예 `batch.step` |
| target_id | text | N | | |
| target_hash | bytea | N | length = 32 | INV-SG-3 |
| related_sig_id | uuid | Y | FK → signature(id) | 확인 서명이 가리키는 수행 서명 |
| signed_at | timestamptz | N | | |

인덱스: `(target_type, target_id)`, `(signer_id, signed_at)`

---

## 5. recipe (RC)

```mermaid
erDiagram
    master_recipe ||--o{ recipe_version : has
    recipe_version ||--o{ recipe_step : has
    recipe_version ||--o{ recipe_material : has
    recipe_version ||--o{ recipe_ipc_spec : has
    recipe_version ||--o{ recipe_hold_rule : has
    material_ref ||--o{ recipe_material : "code"
    equipment_class_ref ||--o{ recipe_step : "class"
    master_recipe { uuid id PK  text product_code UK }
    recipe_version { uuid id PK  uuid recipe_id FK  int version_no  text state }
    recipe_step { uuid id PK  int seq  text step_code  text equipment_class FK  jsonb params }
    recipe_material { uuid id PK  text step_code  text material_code FK  numeric target_qty  numeric tolerance_pct }
    recipe_ipc_spec { uuid id PK  text test_code  numeric lsl  numeric usl  int consecutive_limit }
    recipe_hold_rule { uuid id PK  text rule_key  text from_step_code  text to_step_code  int max_minutes }
    material_ref { text code PK  bool active  int source_version }
    equipment_class_ref { text class PK  bool active  int source_version }
```

**recipe.master_recipe** (루트, D03 결정 5) — `id uuid PK`, `product_code text N unique`, `product_name text N`, `created_at/created_by N`, `version int N default 1`

**recipe.recipe_version**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| recipe_id | uuid | N | FK → master_recipe | |
| version_no | int | N | check > 0, **unique(recipe_id, version_no)** | INV-RC-6 |
| state | text | N | check in (`DRAFT`,`IN_REVIEW`,`APPROVED`,`EFFECTIVE`,`SUPERSEDED`,`RETIRED`) | 06 §4 |
| batch_size / batch_uom | numeric / text | N | check batch_size > 0 | 스케일 기준량 |
| created_by/at, updated_by/at | uuid / timestamptz | N | | 자기 승인 판정(INV-RC-7) |
| submitted_by/at | | Y | | |
| approved_by / approved_sig_id / approved_at | uuid / uuid / timestamptz | Y | | → signature |
| effective_at, superseded_at | timestamptz | Y | | |
| retired_at / retire_reason | | Y | | |
| version | int | N | default 1 | If-Match |

인덱스·제약: **부분 unique `(recipe_id) WHERE state = 'EFFECTIVE'`** (INV-RC-9 최종 방어선)

**recipe.recipe_step** — `id uuid PK`, `recipe_version_id FK ON DELETE CASCADE`, `seq int N check > 0`, `step_code text N`, `unit_procedure text N`, `name text N`, `equipment_class text Y FK → equipment_class_ref(class)`, `requires_verification bool N default false`, `theoretical_yield_pct numeric Y check (0,100]`, `params jsonb N default '{}'`(공정 조건 `{param_code:{min,max,uom,required}}`, 단위 공정별 JSON Schema 검증). **unique(recipe_version_id, seq)**, **unique(recipe_version_id, step_code)**

**recipe.recipe_material** — `id uuid PK`, `recipe_version_id FK CASCADE`, `step_code text N`, `material_code text N FK → material_ref(code)`, `material_name text N`(저장 시 사본에서 복사), `target_qty numeric N check > 0`, `uom text N`, `tolerance_pct numeric N check (> 0 and ≤ 10)`. **unique(recipe_version_id, step_code, material_code)**

**recipe.recipe_ipc_spec** — `id uuid PK`, `recipe_version_id FK CASCADE`, `step_code`, `test_code`, `lsl numeric N`, `usl numeric N`, `uom`, `sample_size int N check > 0`, `consecutive_limit int N default 3 check ≥ 1`, **check (lsl < usl)**, **unique(recipe_version_id, step_code, test_code)**

**recipe.recipe_hold_rule** — `id uuid PK`, `recipe_version_id FK CASCADE`, `rule_key text N`(H1~H5), `from_step_code`, `to_step_code`, `max_minutes int N check > 0`, `warn_pct int N default 80 check (> 0 and < 100)`, **unique(recipe_version_id, rule_key)**

**recipe.material_ref** (사본, 결정 2) — `code text PK`, `name text N`, `type text N check in ('API','EXCIPIENT','PACKAGING')`, `uom text N`, `active bool N`, `source_version int N`, `synced_at timestamptz N`, `source_event_id uuid N`

**recipe.equipment_class_ref** (사본, 결정 2) — `class text PK`, `name text N`, `active bool N`, `source_version int N`, `synced_at timestamptz N`, `source_event_id uuid N`

DELETE 허용: DRAFT 버전의 자식 4개 테이블만(전체 교체 PUT). 앱이 DRAFT 여부를 확인, 승인 이후 행은 트리거로 UPDATE·DELETE 차단(`recipe_version.state <> 'DRAFT'`인 자식 행).

---

## 6. batch (BT)

```mermaid
erDiagram
    batch ||--|{ step : has
    batch ||--o{ batch_hold : has
    batch ||--o{ batch_event : logs
    batch ||--o{ packaging_output : produces
    step ||--o{ step_record : records
    step ||--o{ packaging_material_use : uses
    batch { uuid id PK  text batch_no UK  text state  text hold_state  jsonb recipe_snapshot  int version }
    step { uuid id PK  uuid batch_id FK  int seq  text state  uuid equipment_id  uuid performed_sig_id  uuid verified_sig_id }
    step_record { uuid id PK  uuid step_id FK  text param_code  numeric value  bool in_range }
    batch_hold { uuid id PK  uuid batch_id FK  uuid reason_ref_id  timestamptz released_at }
    packaging_output { uuid id PK  text packaging_lot_no UK  numeric qty }
    packaging_material_use { uuid id PK  uuid material_lot_id  int qty }
    batch_event { bigint seq PK  uuid batch_id FK  text event_type }
    batch_no_counter { text product_code PK  smallint year PK  int last_no }
```

**batch.batch** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| batch_no | text | N | **unique** | `<제품코드>-<YY>-<4자리>` (INV-BT-2) |
| product_code | text | N | | RC 스냅샷에서 |
| recipe_version_id | uuid | N | | → recipe.recipe_version |
| recipe_snapshot | jsonb | N | | 스케일된 스냅샷(INV-BT-1, -5) |
| planned_qty / uom | numeric / text | N | check planned_qty > 0 | |
| state | text | N | check in (`CREATED`,`ISSUED`,`IN_PROGRESS`,`COMPLETED`,`UNDER_REVIEW`,`RELEASED`,`REJECTED`,`CANCELLED`) | 06 §1-1 |
| hold_state | text | N | check in (`NONE`,`ON_HOLD`), default `NONE` | 06 §1-2 |
| post_decision_hold | bool | N | default false | 종결 후 보류 수용(D04 결정 4) |
| created_at / created_by | | N | | |
| issued_at / issued_by | | Y | | |
| cancelled_at / cancelled_by / cancel_reason | | Y | check (state='CANCELLED') = (cancelled_at is not null) | |
| completed_at, review_started_at | timestamptz | Y | | |
| decided_at | timestamptz | Y | | RELEASED·REJECTED 반영 시각(BT 정책이 채움 — INV-BT-19) |
| review_id | uuid | Y | | → review.batch_review |
| version | int | N | default 1 | |

인덱스: `(state)`, `(product_code, created_at)`, `(hold_state) WHERE hold_state = 'ON_HOLD'`

**batch.step**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| batch_id | uuid | N | FK → batch | |
| seq | int | N | **unique(batch_id, seq)** | |
| step_code | text | N | **unique(batch_id, step_code)** | |
| unit_procedure, name | text | N | | |
| equipment_class | text | Y | | 스냅샷에서 |
| requires_verification | bool | N | | |
| state | text | N | check in (`PENDING`,`READY`,`IN_PROGRESS`,`COMPLETED`) | 06 §2 |
| equipment_id | uuid | Y | | → equipment.equipment (MVP 단계당 설비 1대) |
| started_at / started_by | | Y | check (state in ('IN_PROGRESS','COMPLETED')) = (started_at is not null) | INV-BT-20 |
| completed_at / completed_by | | Y | check (state='COMPLETED') = (completed_at is not null) | |
| performed_sig_id, verified_sig_id | uuid | Y | | → signature |
| yield_actual, yield_theoretical, yield_uom | numeric / text | Y | | INV-BT-21 |
| version | int | N | default 1 | INV-BT-12 조건부 갱신 |

인덱스·제약: **부분 unique `(batch_id) WHERE state = 'IN_PROGRESS'`** (배치당 진행 단계 1개, T-BT03)

**batch.step_record** — `id uuid PK`, `step_id FK`, `param_code text N`, `value numeric N`, `uom text N`, `in_range bool N`, `source text N check in ('MANUAL','LINESIM')`, `recorded_by uuid N`, `recorded_at N`, `corrects_id uuid Y FK → step_record`, `correction_reason text Y`, **check (corrects_id is null or correction_reason is not null)** (NFR-DI-003). 인덱스 `(step_id, param_code, recorded_at)`

**batch.batch_hold** — `id uuid PK`, `batch_id FK`, `reason_type text N check in ('DEVIATION')`, `reason_ref_id uuid N`(→ deviation), `placed_at N`, `released_at Y`, `cause_event_id uuid N`. **unique(batch_id, reason_type, reason_ref_id)**, 인덱스 `(batch_id) WHERE released_at IS NULL`

**batch.packaging_output** — `id uuid PK`, `batch_id FK`, `step_id FK → step`, `packaging_lot_no text N unique`(`<batch_no>-P<n>`), `qty numeric N check > 0`, `uom`, `produced_at N` (INV-BT-18)

**batch.packaging_material_use** — `id uuid PK`, `step_id FK`, `material_lot_id uuid N`(→ material.material_lot), `material_code text N`, `qty int N check > 0`(개수), `recorded_by`, `recorded_at`

**batch.batch_event** (append-only, INV-AU-9) — `seq bigserial PK`, `batch_id uuid N FK`, `event_type text N`, `payload jsonb N`, `occurred_at N`. 인덱스 `(batch_id, seq)` (INV-BT-15 재생)

**batch.batch_no_counter** — PK `(product_code, year smallint)`, `last_no int N check ≥ 0` (`INSERT … ON CONFLICT DO UPDATE … RETURNING`)

---

## 7. material (MT)

```mermaid
erDiagram
    material ||--o{ material_lot : has
    material_lot ||--o{ lot_transaction : moves
    material { text code PK  text type  bool active  int version }
    material_lot { uuid id PK  text lot_no UK  text state  date retest_date  date expiry_date  numeric qty_on_hand }
    lot_transaction { uuid id PK  uuid lot_id FK  text kind  numeric qty  uuid source_event_id UK }
```

**material.material** (원료 마스터, 사본의 원본) — `code text PK`, `name text N`, `type text N check in ('API','EXCIPIENT','PACKAGING')`, `uom text N`, `active bool N default true`, `version int N default 1`. 등록·변경 시 `MaterialRegistered`/`MaterialUpdated` 발행(결정 2)

**material.material_lot** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| material_code | text | N | FK → material | 포장재 여부는 `material.type` |
| lot_no | text | N | **unique** | |
| state | text | N | check in (`QUARANTINE`,`RELEASED`,`REJECTED`,`CONSUMED`) | 06 §5 (`EXPIRED` 없음) |
| delivery_name, supplier, manufacturer, manufacturer_lot | text | N | | 입고 필수(INV-MT-6) |
| received_at | timestamptz | N | | |
| retest_date, expiry_date | date | N | **check (retest_date ≤ expiry_date)** | 경과는 계산(INV-MT-2) |
| qty_received | numeric | N | check > 0 | |
| qty_on_hand | numeric | N | **check (qty_on_hand ≥ 0 and qty_on_hand ≤ qty_received)** | INV-MT-4 |
| uom | text | N | | |
| released_at/by, rejected_at/by/reason | | Y | | |
| version | int | N | default 1 | |

인덱스: `(material_code, state, retest_date)` (FEFO 대체 후보, INV-MT-5)

**material.lot_transaction** — `id uuid PK`, `lot_id FK`, `kind text N check in ('RECEIPT','CONSUMPTION')`, `qty numeric N check > 0`, `qty_after numeric N check ≥ 0`, `batch_id uuid Y`, `source_event_id uuid Y` **unique**(소비 멱등), `at timestamptz N`. 인덱스 `(lot_id, at)`

---

## 8. dispensing (DP)

```mermaid
erDiagram
    dispense_order ||--o{ dispense_record : has
    dispense_order { uuid id PK  uuid batch_id  uuid step_id  text material_code  text state }
    dispense_record { uuid id PK  uuid order_id FK  uuid lot_id  numeric net  text source  jsonb label_data }
```

**dispensing.dispense_order** (루트) — `id uuid PK`, `batch_id uuid N`, `step_id uuid N`, `material_code text N`, `material_name text N`, `target_qty numeric N check > 0`, `uom`, `tolerance_pct numeric N`, `state text N check in ('OPEN','IN_PROGRESS','COMPLETED','CANCELLED')`, `created_at N`, `completed_at Y`, `version int N default 1`. **unique(batch_id, step_id, material_code)** (INV-DP-1 멱등), 인덱스 `(batch_id, step_id, state)`

**dispensing.dispense_record**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| order_id | uuid | N | FK → dispense_order | |
| lot_id / lot_no | uuid / text | N | | → material.material_lot |
| scale_id | uuid | N | | → equipment.equipment |
| gross, tare, net | numeric | N | **check (net = gross − tare and net > 0)** | INV-DP-4 |
| source | text | N | check in (`SCALE`,`MANUAL`) | |
| manual_reason, verified_sig_id | text / uuid | Y | **check (source = 'SCALE' or (manual_reason is not null and verified_sig_id is not null))** | INV-DP-5 |
| label_data | jsonb | N | | 원료명·LOT·실측량·배치 번호(INV-DP-9) |
| recorded_by / recorded_at | | N | | |

---

## 9. equipment (EQ)

```mermaid
erDiagram
    equipment_class ||--o{ equipment : classifies
    room ||--o{ equipment : contains
    equipment ||--o{ scale_check : checked
    room ||--o{ line_clearance : cleared
    clearance_template ||--o{ room : "room_class"
    equipment_class { text class PK  int ceht_minutes  int deht_minutes  bool active }
    room { uuid id PK  text code UK  text cleaning_state  timestamptz clean_expires_at }
    equipment { uuid id PK  text code UK  text class FK  text service_state  text cleaning_state  uuid in_use_step_id }
    cleaning_log { uuid id PK  text target_type  uuid target_id  uuid performed_by  uuid verified_by }
    scale_check { uuid id PK  uuid scale_id FK  text result  timestamptz expires_at }
    line_clearance { uuid id PK  uuid room_id FK  uuid batch_id  jsonb checklist }
    clearance_template { text room_class PK  jsonb items }
```

**equipment.equipment_class** (등급 마스터, 사본의 원본 — T-EQ01의 `class_policy` 대체) — `class text PK`, `name text N`, `ceht_minutes int N check > 0`(청소 유효기간), `deht_minutes int N check > 0`(미청소 허용), `active bool N default true`, `version int N default 1`. 등록·변경 시 `EquipmentClassRegistered`/`EquipmentClassUpdated` 발행(결정 2)

**equipment.room** (루트) — `id uuid PK`, `code text N unique`, `name`, `room_class text N FK → clearance_template`, `cleaning_state text N check in ('CLEAN','DIRTY')`(IN_USE는 계산 — 06 §6-3), `ceht_minutes`·`deht_minutes int N`, `cleaned_at`·`clean_expires_at`·`dirty_since`·`dirty_expires_at Y`, `dirty_hold_exceeded bool N default false`, `version`

**equipment.equipment** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| code | text | N | **unique** | |
| name | text | N | | |
| class | text | N | FK → equipment_class | |
| kind | text | N | check in (`GENERAL`,`SCALE`) | |
| room_id | uuid | N | FK → room | |
| service_state | text | N | check in (`ACTIVE`,`OUT_OF_SERVICE`), default `ACTIVE` | 06 §6-2 |
| cleaning_state | text | N | check in (`DIRTY`,`CLEAN`,`IN_USE`), default `DIRTY` | 06 §6-1 |
| cleaned_at, clean_expires_at | timestamptz | Y | | `clean_expires_at = cleaned_at + CEHT`(당시 값 고정) |
| dirty_since, dirty_expires_at | timestamptz | Y | | `dirty_expires_at = dirty_since + DEHT` |
| dirty_hold_exceeded | bool | N | default false | 1회 플래그 |
| in_use_batch_id, in_use_step_id | uuid | Y | **check ((cleaning_state = 'IN_USE') = (in_use_step_id is not null))** | INV-EQ-12 예약 |
| version | int | N | default 1 | |

제약: **check (not (service_state = 'OUT_OF_SERVICE' and cleaning_state = 'IN_USE'))**. 인덱스: `(dirty_expires_at) WHERE cleaning_state = 'DIRTY' AND NOT dirty_hold_exceeded`(스케줄러), `(room_id)`

**equipment.cleaning_log** — `id uuid PK`, `target_type text N check in ('EQUIPMENT','ROOM')`, `target_id uuid N`, `performed_by`·`verified_by uuid N` **check (performed_by <> verified_by)**(INV-EQ-4), `performed_sig_id`·`verified_sig_id uuid N`, `cleaned_at N`, `expires_at N`. 인덱스 `(target_type, target_id, cleaned_at desc)`
(대상이 두 테이블이라 FK 없음 — 같은 스키마 안 다형 참조, 앱이 검증)

**equipment.scale_check** — `id uuid PK`, `scale_id FK → equipment`, `check_weight numeric N`, `measured numeric N`, `tolerance_pct numeric N`, `result text N check in ('PASS','FAIL')`, `checked_by N`, `checked_at N`, `expires_at N`. 인덱스 `(scale_id, checked_at desc)`

**equipment.clearance_template** — `room_class text PK`, `items jsonb N`, `version int N`

**equipment.line_clearance** — `id uuid PK`, `room_id FK`, `batch_id uuid N`, `checklist jsonb N`, `performed_by`·`verified_by uuid N` **check (performed_by <> verified_by)**, `performed_sig_id`·`verified_sig_id N`, `cleared_at N`. 인덱스 `(room_id, cleared_at desc)`

---

## 10. holdtime (HT)

```mermaid
erDiagram
    hold_clock { uuid id PK  uuid batch_id  text rule_key  text state  timestamptz warn_at  timestamptz deadline_at  timestamptz exceeded_at }
```

**holdtime.hold_clock** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| batch_id | uuid | N | **unique(batch_id, rule_key)** | INV-HT-1 멱등 |
| rule_key, from_step_code, to_step_code | text | N | | |
| started_at, warn_at, deadline_at | timestamptz | N | **check (started_at < warn_at and warn_at < deadline_at)** | |
| warned_at, exceeded_at, stopped_at | timestamptz | Y | | 1회 이벤트 기록 |
| state | text | N | check in (`RUNNING`,`STOPPED`,`EXCEPTION_APPROVED`) | 06 §7 |
| exception_sig_id, exception_deviation_id, exception_reason | | Y | **check ((state = 'EXCEPTION_APPROVED') <= (exception_sig_id is not null and exception_deviation_id is not null))** (승인했으면 둘 다 있음) | INV-HT-4 |
| version | int | N | default 1 | |

인덱스: `(warn_at) WHERE state = 'RUNNING' AND warned_at IS NULL`, `(deadline_at) WHERE state = 'RUNNING' AND exceeded_at IS NULL` (스케줄러)

---

## 11. quality (QC)

```mermaid
erDiagram
    ipc_series ||--o{ ipc_result : has
    ipc_result |o--o| ipc_result : corrects
    ipc_series { uuid id PK  uuid batch_id  uuid step_id  text test_code  int consecutive_fail }
    ipc_result { uuid id PK  uuid series_id FK  int sample_no  numeric value  text verdict  uuid corrects_id }
```

**quality.ipc_series** (루트) — `id uuid PK`, `batch_id`·`step_id uuid N`, `test_code text N`, `consecutive_fail int N default 0 check ≥ 0`, `excursion_seq int N default 0`, `excursion_open bool N default false`, `version`. **unique(batch_id, step_id, test_code)**

**quality.ipc_result**

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| series_id | uuid | N | FK → ipc_series | |
| sample_no | int | N | check > 0 | |
| values | numeric[] | N | | 개별 측정값 |
| value | numeric | N | | 평균(판정값, INV-QC-3) |
| verdict | text | N | check in (`PASS`,`FAIL`) | |
| lsl, usl, uom | numeric / text | N | | 판정 근거 복사 |
| instrument_id | text | N | | INV-QC-6 |
| source | text | N | check in (`INSTRUMENT`,`MANUAL`,`LINESIM`) | |
| manual_reason | text | Y | check (source <> 'MANUAL' or manual_reason is not null) | |
| corrects_id / correction_reason | uuid / text | Y | FK → ipc_result, check (corrects_id is null or correction_reason is not null) | INV-QC-5 |
| recorded_by / recorded_at | | N | | |

제약: **부분 unique `(series_id, sample_no) WHERE corrects_id IS NULL`** (원본 1개, 정정은 추가 행)

---

## 12. deviation (DV)

```mermaid
erDiagram
    deviation ||--o{ capa : has
    severity_policy ||--o{ deviation : "source_type"
    deviation { uuid id PK  text dev_no UK  text source_key UK  text severity  text state }
    capa { uuid id PK  uuid deviation_id FK  text kind  text state }
    severity_policy { text source_type PK  text default_severity }
    dev_no_counter { smallint year PK  int last_no }
```

**deviation.deviation** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | |
| dev_no | text | N | **unique** | `DEV-<YY>-<4자리>` |
| batch_id | uuid | N | | → batch.batch |
| source_type | text | N | check in (`IPC`,`HOLD_TIME`,`PROCESS_PARAM`,`MANUAL`) | |
| source_key | text | Y | **unique** (MANUAL은 null) | INV-DV-1 중복 방지 |
| severity | text | N | check in (`MINOR`,`MAJOR`,`CRITICAL`) | |
| state | text | N | check in (`OPEN`,`UNDER_INVESTIGATION`,`PENDING_APPROVAL`,`CLOSED`) | 06 §3 |
| title, description | text | N | | |
| refs | jsonb | N | default `'[]'` | INV-DV-6 |
| raised_by / raised_at | | N | | |
| assignee_id | uuid | Y | | |
| root_cause | text | Y | | |
| impact_assessment | text | Y | check in (`NO_IMPACT`,`IMPACT_ASSESSED`,`BATCH_REJECT_RECOMMENDED`) | |
| capa_not_required_reason | text | Y | | |
| hold_requested, hold_release_requested | bool | N | default false | 06 §3 |
| closed_sig_id / closed_at | | Y | check (state = 'CLOSED') = (closed_at is not null) | |
| version | int | N | default 1 | |

인덱스: `(batch_id, state)` (RV `OpenByBatch`)

**deviation.capa** — `id uuid PK`, `deviation_id FK`, `kind text N check in ('CORRECTIVE','PREVENTIVE')`, `description N`, `owner_id uuid N`, `due_date date N`, `state text N check in ('OPEN','DONE') default 'OPEN'`

**deviation.severity_policy** — `source_type text PK`(위 4개), `default_severity text N check in ('MINOR','MAJOR','CRITICAL')`

**deviation.dev_no_counter** — `year smallint PK`, `last_no int N`

---

## 13. genealogy (GN)

```mermaid
erDiagram
    node ||--o{ link : from
    node ||--o{ link : to
    node { uuid id PK  text node_type  text ref_id  text display_state }
    link { uuid id PK  uuid from_node FK  uuid to_node FK  uuid source_event_id  timestamptz voided_at }
```

**genealogy.node** — `id uuid PK`, `node_type text N check in ('MATERIAL_LOT','BATCH','INTERMEDIATE','PACKAGING_LOT','PACKAGING_MATERIAL_LOT')`, `ref_id text N`, `label text N`, `display_state text Y`(표시용, 상태 기계 아님). **unique(node_type, ref_id)**

**genealogy.link** — `id uuid PK`, `from_node`·`to_node uuid N FK → node`, **check (from_node <> to_node)**, `qty numeric Y`, `uom text Y`, `source_event_id uuid N`, `created_at N`, `voided_at`·`voided_reason Y`, **check (voided_at is null or voided_reason is not null)**. **unique(from_node, to_node, source_event_id)**, 인덱스 `(from_node)`, `(to_node)`

---

## 14. linesim (LS)

```mermaid
erDiagram
    received_event { text event_id PK  text event_type  jsonb payload  text result  text error_code }
```

**linesim.received_event** — 애그리거트 없음(수신 로그)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| event_id | text | N | PK | 외부 ID, 중복 수신 무시(INV-LS-1) |
| source | text | N | | |
| event_type | text | N | | |
| payload | jsonb | N | | 원문 보관(REQ-LS-002) |
| original_at | timestamptz | Y | | 시뮬레이터 시각(저장 기준 아님 — INV-LS-4) |
| received_at | timestamptz | N | | |
| processed_at | timestamptz | Y | | |
| result | text | Y | check in (`ACCEPTED`,`REJECTED`,`LS_UNKNOWN_EVENT_TYPE`) | 07 §LS |
| error_code | text | Y | check (result <> 'REJECTED' or error_code is not null) | 도메인 코드 |

인덱스: `(received_at)`, `(result) WHERE result <> 'ACCEPTED'`

---

## 15. review (RV)

```mermaid
erDiagram
    batch_review ||--o{ review_item : "batch_id"
    batch_review { uuid id PK  uuid batch_id UK  text state  uuid decision_sig_id }
    review_item { uuid id PK  uuid batch_id  text kind  text ref_id  timestamptz acknowledged_at }
    record_counter { uuid batch_id PK  text kind PK  int count }
```

**review.batch_review** (루트)

| 컬럼 | 타입 | NULL | 기본값·제약 | 설명 |
|---|---|---|---|---|
| id | uuid | N | PK | 이벤트의 review_id |
| batch_id | uuid | N | **unique** | 배치당 검토 1개(06 §8) |
| state | text | N | check in (`IN_REVIEW`,`RELEASED`,`REJECTED`) | `NOT_STARTED` 없음 |
| reviewer_id / started_at | | N | | |
| total_record_count, exception_count | int | N | check ≥ 0 | INV-RV-5 |
| decision_sig_id, decided_by, decided_at | | Y | **check ((state = 'IN_REVIEW') = (decided_at is null))** | |
| decision_reason | text | Y | check (state <> 'REJECTED' or decision_reason is not null) | |
| version | int | N | default 1 | |

**review.review_item** (읽기 모델 — 검토 시작 전부터 쌓임) — `id uuid PK`, `batch_id uuid N`, `kind text N check in ('DEVIATION','BLOCKED_ATTEMPT','MANUAL_ENTRY','CORRECTION','PARAM_OUT_OF_RANGE','HOLD_TIME_WARNING','HOLD_TIME_EXCEPTION','DIRTY_HOLD_EXCEEDED','SIGNATURE_INVALID','LINESIM_REJECTED')`, `ref_type text N`, `ref_id text N`, `severity text Y`, `summary text N`, `occurred_at N`, `acknowledged_by`·`acknowledged_at`·`comment Y`. **unique(batch_id, kind, ref_type, ref_id)**(멱등), 인덱스 `(batch_id) WHERE acknowledged_at IS NULL`

**review.record_counter** — PK `(batch_id, kind)`, `count int N check ≥ 0` (INV-RV-5 분모)

---

## 16. 제약·인덱스 총괄

### 16-1. 상태 CHECK (D04 `06-state-machines.md`와 대조)

| 테이블.컬럼 | 값 | 06 절 |
|---|---|---|
| batch.batch.state | CREATED, ISSUED, IN_PROGRESS, COMPLETED, UNDER_REVIEW, RELEASED, REJECTED, CANCELLED | §1-1 |
| batch.batch.hold_state | NONE, ON_HOLD | §1-2 |
| batch.step.state | PENDING, READY, IN_PROGRESS, COMPLETED | §2 |
| deviation.deviation.state | OPEN, UNDER_INVESTIGATION, PENDING_APPROVAL, CLOSED | §3 |
| recipe.recipe_version.state | DRAFT, IN_REVIEW, APPROVED, EFFECTIVE, SUPERSEDED, RETIRED | §4 |
| material.material_lot.state | QUARANTINE, RELEASED, REJECTED, CONSUMED | §5 |
| equipment.equipment.cleaning_state | DIRTY, CLEAN, IN_USE | §6-1 |
| equipment.equipment.service_state | ACTIVE, OUT_OF_SERVICE | §6-2 |
| equipment.room.cleaning_state | CLEAN, DIRTY | §6-3 |
| holdtime.hold_clock.state | RUNNING, STOPPED, EXCEPTION_APPROVED | §7 |
| review.batch_review.state | IN_REVIEW, RELEASED, REJECTED | §8 |
| dispensing.dispense_order.state | OPEN, IN_PROGRESS, COMPLETED, CANCELLED | §9 |
| identity.app_user.state | ACTIVE, DISABLED | §9 |

### 16-2. unique 제약 (동시성·멱등 방어선 표시 ★)

| 테이블 | unique | 목적 |
|---|---|---|
| platform.inbox_dedup | PK(consumer, event_id) | ★ 구독 멱등(INV-PL-3) |
| platform.idempotency_key | PK(key, actor_id) | ★ 요청 멱등(INV-PL-1) |
| identity.app_user | login_id | INV-ID-4 |
| recipe.master_recipe | product_code | |
| recipe.recipe_version | (recipe_id, version_no) | ★ INV-RC-6 |
| recipe.recipe_version | (recipe_id) WHERE state='EFFECTIVE' | ★ INV-RC-9 |
| recipe.recipe_step | (recipe_version_id, seq), (recipe_version_id, step_code) | INV-RC-1 |
| recipe.recipe_material | (recipe_version_id, step_code, material_code) | |
| recipe.recipe_ipc_spec | (recipe_version_id, step_code, test_code) | |
| recipe.recipe_hold_rule | (recipe_version_id, rule_key) | |
| batch.batch | batch_no | ★ INV-BT-2 |
| batch.step | (batch_id, seq), (batch_id, step_code) | |
| batch.step | (batch_id) WHERE state='IN_PROGRESS' | ★ T-BT03 |
| batch.batch_hold | (batch_id, reason_type, reason_ref_id) | ★ 보류 요청 멱등 |
| batch.packaging_output | packaging_lot_no | INV-BT-18 |
| material.material_lot | lot_no | |
| material.lot_transaction | source_event_id | ★ 소비 멱등 |
| dispensing.dispense_order | (batch_id, step_id, material_code) | ★ INV-DP-1 |
| equipment.equipment, equipment.room | code | |
| holdtime.hold_clock | (batch_id, rule_key) | ★ INV-HT-1 |
| quality.ipc_series | (batch_id, step_id, test_code) | ★ INV-QC-4 |
| quality.ipc_result | (series_id, sample_no) WHERE corrects_id IS NULL | |
| deviation.deviation | dev_no, source_key | ★ INV-DV-1 |
| genealogy.node | (node_type, ref_id) | |
| genealogy.link | (from_node, to_node, source_event_id) | ★ INV-GN-2 |
| linesim.received_event | PK event_id | ★ INV-LS-1 |
| review.batch_review | batch_id | ★ 06 §8 |
| review.review_item | (batch_id, kind, ref_type, ref_id) | ★ INV-RV-2 |

### 16-3. 조건부 갱신 (CHECK가 아니라 SQL 패턴)

| 대상 | SQL | 0행이면 |
|---|---|---|
| batch.step 착수 | `UPDATE … SET state='IN_PROGRESS', version=version+1 WHERE id=$1 AND state='READY' AND version=$2` | 재조회 → `BT_CONCURRENT_MODIFICATION`/`BT_INVALID_STEP_STATE` |
| equipment 예약 | `UPDATE … SET cleaning_state='IN_USE', in_use_batch_id=$b, in_use_step_id=$s WHERE id=$1 AND cleaning_state='CLEAN' AND in_use_step_id IS NULL AND service_state='ACTIVE' AND clean_expires_at > $now` | `EQ_IN_USE_BY_OTHER_BATCH` 등 |
| material_lot 차감 | `UPDATE … SET qty_on_hand = qty_on_hand − $q WHERE id=$1 AND qty_on_hand ≥ $q` | dead-letter + 경고 |
| 애그리거트 저장 공통 | `… WHERE id=$1 AND version=$2` | `<CTX>_CONCURRENT_MODIFICATION` 계열 |

### 16-4. 교차 스키마 FK: **0개**
다른 컨텍스트 ID는 모두 `uuid`/`text` 값으로만 저장(표의 `→ ctx.table`). archtest R8이 SQL 문자열의 스키마 참조를 검사(결정 3).

---

## 17. 감사 원장 증가량 추정

가정: 제품 PRD-A 1배치 = 단위 공정 7단계, 원료 10종, 타정 8시간·IPC 4항목 30분마다, 보관 규칙 3개, 설비 7대.

| 출처 | 배치당 행 수 | 근거 |
|---|---|---|
| 배치 생성·발행·완료·검토 반영 | 5 | 06 §1 |
| 단계 착수·기록·수행 서명·확인·완료 | 7 × 약 5 = 35 | 06 §2 |
| 칭량(스캔·확정·지시 완료) | 10 × 3 = 30 | 06 §9 |
| IPC 기록 | 타정 16회 × 4항목 + 코팅 8회 × 2 = 80 | T-QC01 |
| 설비 예약·해제·청소 | 7 × 3 = 21 | 06 §6 |
| 보관 시계 시작·경고·정지 | 3 × 3 = 9 | 06 §7 |
| 원료 소비(system) | 10 | 06 §5 |
| 서명·재인증 실패·차단(BLOCKED) | 약 20 | 추정 |
| 검토·확인·결정 | 약 15 | 06 §8 |
| **합계** | **약 225 (여유 포함 300)** | |

- 행 크기: before/after jsonb 포함 평균 약 1.5 KB → **배치당 약 0.45 MB**, 인덱스 포함 약 0.7 MB
- 데모 기준 하루 2배치 × 250일 = 500배치/년 → **연 약 15만 행, 약 350 MB**. 해시 체인 전체 검증(T-AU02) 15만 행은 수 초 수준 — 체크포인트로 증분 검증 가능
- `batch.batch_event`는 배치당 약 60행(상태 변경만), outbox는 30일 정리로 수만 행 이내 유지

---

## 18. D05에서 바뀐 것 (→ 다른 문서 반영)

| # | 내용 | 반영 |
|---|---|---|
| 1 | 상태 컬럼 `status` → `state` (`material_lot`, `app_user`), 설비 `clean_state` → `cleaning_state` + `service_state` | T-MT01, T-ID01, 06 본문 표기 |
| 2 | `equipment.class_policy(deht_minutes, cht_minutes)` → `equipment.equipment_class(ceht_minutes, deht_minutes)` (D03 CEHT/DEHT 정정 반영) | T-EQ01 |
| 3 | RC 사본 테이블 `material_ref`, `equipment_class_ref` + 이벤트 4종(`MaterialRegistered/Updated`, `EquipmentClassRegistered/Updated`) + 재동기화 조회 포트 | T-RC01, T-MT01, T-EQ01, 04, 05, C02 |
| 4 | 새 에러 코드 `RC_UNKNOWN_MATERIAL`, `RC_UNKNOWN_EQUIPMENT_CLASS`(422) | 07 |
| 5 | `material.lot_transaction` 추가(소비 이력·멱등), LOT 입고 필수 컬럼, `kind` 대신 `material.type` | T-MT01, 05 §2.7 |
| 6 | `batch.packaging_output`, `batch.packaging_material_use`, step 수율·서명 컬럼, `post_decision_hold`, `decided_at` | T-BT01, T-GN01 |
| 7 | `batch.batch`의 출하 결과 컬럼은 BT 정책이 채움(RV가 쓰지 않음) | T-RV02 |
| 8 | `audit.chain_head`(seq·해시 직렬화), `audit_entry.cause_event_id` | T-AU01 |
| 9 | `platform.idempotency_key.state`(처리 중 표시) | T-PL02 |
| 10 | 보존 기간: outbox·inbox 30일, 멱등성 키 24시간 | T-PL02 |
| 11 | archtest R8(SQL 스키마 참조 검사) | C03, 00_프로젝트초기설정, 05 §7 |
| 12 | 단계당 설비 1대(MVP) — 05의 `equipment_ids` → `equipment_id` | 05 §2.6 |
