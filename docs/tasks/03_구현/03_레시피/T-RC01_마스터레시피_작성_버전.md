# T-RC01 — 마스터 레시피 작성 · 버전 관리

| 항목 | 내용 |
|---|---|
| 도메인 | RC 레시피 (지원) |
| 주차 | W2 (4~5일차) |
| 브랜치 | `feat/T-RC01-master-recipe` |
| 선행 | T-ID01, T-AU01 |
| 요구사항 | REQ-RC-001, REQ-RC-002, REQ-RC-004 |
| 관련 시나리오 | 전체의 입력 (순서·조건·규격·보관시간의 출처) |

## 1. 목표
관리자가 제품별 마스터 레시피(ISA-88 간소 모델)를 DRAFT 버전으로 작성·수정하고, 새 버전을 이전 버전에서 복제해 만들 수 있다. 이후 모든 강제 규칙의 **기준 데이터**가 여기서 나온다.

## 2. 도메인 규칙
- INV-RC-1: 레시피 버전 = 단계 목록(순서 `seq` 1..n 연속, `step_code` 유일) + 원료 지시 + IPC 규격 + 보관 시간 규칙 + 공정 파라미터.
- INV-RC-2: DRAFT만 수정 가능. IN_REVIEW 이후는 읽기 전용.
- INV-RC-3: 원료 지시의 `step_code`는 칭량 단위 공정 단계여야 함. 허용 오차 0 < tol ≤ 10%.
- INV-RC-4: IPC 규격 `lsl < usl`, 연속 이탈 한도 ≥ 1 (기본 3).
- INV-RC-5: 보관 시간 규칙의 from/to 단계는 존재하고 from.seq < to.seq, `max_minutes > 0`, `0 < warn_pct < 100`.
- INV-RC-6: 새 버전 번호 = 해당 레시피 최대 버전 + 1, 동시 생성 시 하나만 성공.

## 3. 시스템 설계
- 애그리거트: `MasterRecipe`(루트: 제품 코드·이름) / `RecipeVersion`(별도 애그리거트 — 버전마다 독립 트랜잭션)
- 공정 단위(UnitProcedure) 값: `DISPENSING, BLENDING, GRANULATION, DRYING, COMPRESSION, COATING, PACKAGING`
- 제공 포트(BT용, T-BT01에서 사용): `RecipeCatalog.GetEffectiveVersion(productCode)`, `RecipeCatalog.GetVersion(id) → RecipeSnapshot`
- `RecipeSnapshot`은 **공개 언어** — `internal/recipe/contract/types.go`에 버전 필드(`schema_version`)와 함께 정의. BT는 이 구조만 안다.
- 감사 action: `recipe.version.created|updated|cloned`

## 4. DB — `0006_rc_recipe.up.sql`
D05의 `recipe.*` 테이블: `master_recipe`, `recipe_version`, `recipe_step`, `recipe_material`, `recipe_ipc_spec`, `recipe_hold_rule`
- `unique(recipe_id, version_no)`, `unique(recipe_version_id, seq)`, `unique(recipe_version_id, step_code)`
- D05 결정 2: 사본 테이블 `recipe.material_ref(code, name, type, uom, active, source_version)`, `recipe.equipment_class_ref(class, name, active, source_version)` — MT·EQ 이벤트(`MaterialRegistered/Updated`, `EquipmentClassRegistered/Updated`) 구독으로 갱신. 저장·제출 시 사본에 없거나 비활성이면 `RC_UNKNOWN_MATERIAL`·`RC_UNKNOWN_EQUIPMENT_CLASS`(INV-RC-11). 재동기화 관리 명령 `recipe-ref resync`. 상세 `docs/design/08-erd.md` §5
- `params jsonb`: 단계별 공정 조건(예: 혼합 시간 분, 건조 온도, LOD 목표) — 스키마는 단위 공정별 JSON Schema로 검증
시드: 제품 2종 (`PRD-A` 아세트아미노펜 500mg 정 가상, `PRD-B` 가상 필름코팅정)의 v1 DRAFT — 7개 단위 공정, 원료 10종 중 일부, IPC(무게·경도·두께·마손도), 보관 규칙 3개(과립→타정, 타정→코팅, 코팅→포장)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/recipe/domain/{recipe,version,step,spec,holdrule}.go` | 불변식 검사 |
| `internal/recipe/domain/params_schema.go` | 단위 공정별 파라미터 검증 |
| `internal/recipe/app/{commands,queries,snapshot,ports}.go` | CreateRecipe, CreateDraftVersion, UpdateDraft, CloneVersion |
| `internal/recipe/adapter/pg/*.go`, `adapter/http/*.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/recipe/recipes` | ADMIN | 201 | `RC_PRODUCT_EXISTS` |
| GET | `/api/v1/recipe/recipes` / `{id}` | 로그인 | 200 | |
| POST | `/api/v1/recipe/recipes/{id}/versions` (빈 DRAFT 또는 `cloneFrom`) | ADMIN | 201 | `RC_VERSION_CONFLICT` |
| PUT | `/api/v1/recipe/versions/{vid}` (전체 교체, If-Match) | ADMIN | 200 | `RC_NOT_DRAFT`, `RC_INVALID_STEP_ORDER`, `RC_INVALID_SPEC`, `RC_INVALID_HOLD_RULE` |
| GET | `/api/v1/recipe/versions/{vid}` | 로그인 | 200 스냅샷 | |

## 7. 화면 (`/admin/recipes`)
- 레시피 목록 → 버전 목록(상태 배지)
- `RecipeEditorPage`: 탭 5개 — 단계(순서 드래그, 단위 공정 선택, 확인 필요 여부) / 원료 / IPC 규격 / 보관 시간 / 공정 파라미터
- 저장 시 서버 검증 오류를 해당 탭·필드에 표시
- 버전 비교(이전 버전 대비 diff) — 간단한 표 diff

## 8. 시험
- 단위: INV-RC-1~5 각각, 파라미터 스키마 검증
- 통합: `TestRC_REQ002_OnlyDraftEditable`, `TestRC_ConcurrentVersionCreate_OneWins`, 수정 시 감사 before/after
- 화면: 단계 순서 변경 후 저장 페이로드, 서버 오류 필드 매핑
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestRC_REQ001_VersionStructureValidated`, `TestRC_REQ004_HoldRuleLimitsAndWarnThresholdValidated`

## 9. 완료 조건
- [ ] 시드 2개 제품 v1 DRAFT가 모든 불변식 통과
- [ ] RecipeSnapshot 구조 문서화(`docs/design/recipe-snapshot.md`)
- [ ] DRAFT 외 수정 시도는 409 + 감사 BLOCKED

## 10. 하지 않는 것
검토·승인·유효화(T-RC02), 배치 생성(T-BT01).

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-RC01 마스터 레시피 작성·버전.
RecipeVersion은 MasterRecipe 애그리거트 안에 둔다(D03 결정 5 — INV-RC-9를 한 tx로).
RecipeSnapshot은 BT와의 공개 언어이므로 schema_version을 포함하고, 필드마다 주석으로 의미를 적어라.
시드 레시피의 공정 조건 값은 그럴듯한 합성값으로 하되 '합성 데이터' 주석을 달아라.
```
