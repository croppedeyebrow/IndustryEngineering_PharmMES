# 07 — 에러 코드와 HTTP 매핑

| 항목 | 내용 |
|---|---|
| 목적 | 모든 에러 코드의 이름·HTTP 상태·의미·근거 불변식·감사 기록 여부를 한 곳에 확정 |
| 작업 | D04 · 브랜치 `docs/D04-state-machines` |
| 근거 | `06-state-machines.md`, `05-domain-model.md`, C03 §API 규칙(problem+json), T-PL02 에러 모델, 작업 문서 API 표 |
| 연관 | `internal/platform/problem`(T-PL02), 각 컨텍스트 `adapter/http` 매핑 표, `web/src/shared/api/problem.ts` |
| 상태 | v1 — 코드 추가는 이 문서에 먼저 행을 넣고 구현(삭제·이름 변경은 D08 이후 ADR) |

---

## 1. HTTP 상태 결정 규칙 (D04 결정 1)

| HTTP | 언제 | 예 |
|---|---|---|
| **400** | 요청 형식 자체가 틀림(JSON 파싱 실패, 필수 헤더 없음) | `PL_BAD_REQUEST`, `PL_IDEMPOTENCY_KEY_REQUIRED` |
| **401** | 인증 안 됨·로그인 실패. 프론트는 401을 받으면 로그인 화면으로 이동 | `ID_UNAUTHENTICATED`, `ID_INVALID_CREDENTIALS`, `ID_ACCOUNT_LOCKED` |
| **403** | **역할**이 없음(사람·기록과 무관한 고정 권한) | `ID_FORBIDDEN`, `SG_ROLE_NOT_ALLOWED` |
| **404** | 대상 없음 | `PL_NOT_FOUND` |
| **409** | 요청은 올바르지만 **현재 상태·게이트·동시성·중복·직무 분리** 규칙 때문에 지금 할 수 없음 | `BT_SEQUENCE_VIOLATION`, `EQ_CLEAN_EXPIRED`, `RV_OPEN_DEVIATION_EXISTS`, `RC_SELF_APPROVAL` |
| **422** | 상태와 무관하게 **입력값**이 규칙에 맞지 않음(범위·규격·필수 사유·재인증 비밀번호) | `DP_OUT_OF_TOLERANCE`, `RC_INVALID_SPEC`, `AU_REASON_REQUIRED`, `SG_REAUTH_FAILED` |
| **500** | 예상하지 못한 오류(상세는 로그에만) | `PL_INTERNAL` |

판단 순서: 형식(400) → 인증(401) → 역할(403) → 대상 존재(404) → 입력값(422) → 상태·게이트(409).

결정 메모
- **직무 분리(본인 승인·같은 사람 확인·독립성)는 409.** 역할은 있으나 *이 기록에 대해* 지금 이 사람이 할 수 없다는 상태 규칙이고, 403은 "역할 없음" 화면으로 처리되므로 구분한다.
- **재인증 실패(`SG_REAUTH_FAILED`)는 422.** 401이면 프론트가 세션 만료로 보고 로그아웃시키므로 서명 모달 안에서 다시 입력받도록 422.
- **중복 생성(`*_EXISTS`, `RC_VERSION_CONFLICT`)은 409.**
- 작업 문서의 기존 409(T-BT02, T-DP01, T-RC01, T-RC02, T-RV02)와 일치.

## 2. 응답 형식 (problem+json, C03)

```json
{
  "type": "https://pharmmes.local/problems/BT_SEQUENCE_VIOLATION",
  "title": "단계 순서 위반",
  "status": 409,
  "code": "BT_SEQUENCE_VIOLATION",
  "detail": "직전 단계 '혼합'이 완료되지 않았습니다.",
  "blockReasons": [
    {"code": "BT_SEQUENCE_VIOLATION", "detail": "…", "ref": {"stepId": "…"}},
    {"code": "EQ_CLEAN_EXPIRED", "detail": "…", "ref": {"equipmentId": "…", "expiredAt": "…"}}
  ],
  "alternatives": []
}
```
- 게이트가 여러 개 실패하면(INV-BT-11, INV-RV-7) `blockReasons`에 **전부**, 최상위 `code`는 **게이트 평가 순서상 첫 번째**(05 §5 순서) — 같은 입력이면 항상 같은 코드.
- `alternatives`는 `DP_LOT_NOT_ELIGIBLE`에서만(대체 LOT FEFO 3개).
- `detail`은 한국어 화면 문구. 내부 정보(SQL·스택)는 넣지 않는다.

## 3. 감사 기록 규칙

| 구분 | 감사 |
|---|---|
| 업무 컨텍스트 코드(PL·ID 인증 제외)로 상태 변경 명령이 거부됨 | tx 롤백 후 별도 tx로 `<ctx>.<대상>.<명령>.BLOCKED` + `blockReasons` (INV-AU-5, REQ-AU-004) |
| `ID_FORBIDDEN` | `identity.access.BLOCKED` (INV-ID-6) |
| `SG_REAUTH_FAILED` | `signature.reauth_failed` (실패 카운트 포함) |
| `ID_INVALID_CREDENTIALS`, `ID_ACCOUNT_LOCKED` | `identity.session.login_failed`, `identity.session.locked` |
| `PL_*`, `ID_UNAUTHENTICATED`, 조회(GET) 실패 | 감사 없음(로그만) |

---

## 4. 코드 목록

열: 코드 · HTTP · 의미 · 근거 · BLOCKED 감사(✓/—) · 작업. 🆕 = D04에서 새로 정한 코드.

### PL 플랫폼

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `PL_BAD_REQUEST` 🆕 | 400 | 요청 본문 파싱 실패·형식 오류 | C03 | — | T-PL02 |
| `PL_IDEMPOTENCY_KEY_REQUIRED` | 400 | 상태 변경 요청에 `Idempotency-Key` 없음 | INV-PL-1 | — | T-PL02 |
| `PL_IDEMPOTENCY_KEY_REUSED` | 422 | 같은 키, 다른 본문 | INV-PL-1 | — | T-PL02 |
| `PL_REQUEST_IN_PROGRESS` | 409 | 같은 키의 첫 요청이 아직 처리 중 | INV-PL-1 | — | T-PL02 |
| `PL_VALIDATION_FAILED` 🆕 | 422 | 필수 필드 누락·타입 범위 위반(도메인 규칙 이전 단계) | C03 | — | T-PL02 |
| `PL_NOT_FOUND` 🆕 | 404 | 대상 리소스 없음 | — | — | T-PL02 |
| `PL_INTERNAL` 🆕 | 500 | 예상하지 못한 오류 | — | — | T-PL02 |

### AU 감사

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `AU_REASON_REQUIRED` | 422 | 사유 필수 행위에 사유 없음 | INV-AU-4 | ✓ | T-AU01 (전 컨텍스트 공용) |

### ID 식별인증

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `ID_UNAUTHENTICATED` 🆕 | 401 | 세션 없음·만료 | INV-ID-3, NFR-SEC-001 | — | T-ID01 |
| `ID_INVALID_CREDENTIALS` | 401 | 로그인 ID·비밀번호 불일치 | INV-ID-2 | login_failed | T-ID01 |
| `ID_ACCOUNT_LOCKED` | 401 | 5회 실패로 30분 잠김 | INV-ID-2 | locked | T-ID01 |
| `ID_FORBIDDEN` 🆕 | 403 | 역할 권한 없음 | INV-ID-6 | ✓ | T-ID01 |
| `ID_LOGIN_ID_TAKEN` | 409 | 로그인 ID 중복·재사용 | INV-ID-4 | ✓ | T-ID01 |

### SG 전자서명

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `SG_REAUTH_FAILED` | 422 | 서명 재인증 실패 | INV-SG-2 | reauth_failed | T-SG01 |
| `SG_ROLE_NOT_ALLOWED` 🆕 | 403 | 의미별 허용 역할 아님(예: OPERATOR의 APPROVED, ADMIN 단독의 업무 서명) | INV-SG-5, NFR-SEC-002 | ✓ | T-SG01 |
| `SG_SAME_PERSON` | 409 | 확인자 = 수행자 | INV-SG-6 | ✓ | T-SG02 |
| `SG_TARGET_CHANGED` | 409 | 수행 서명 후 기록 변경 — 수행 서명 다시 | INV-SG-8 | ✓ | T-SG02 |

### RC 레시피

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `RC_PRODUCT_EXISTS` | 409 | 제품 코드 중복 | — | ✓ | T-RC01 |
| `RC_VERSION_CONFLICT` | 409 | 버전 번호 동시 생성·If-Match 불일치 | INV-RC-6 | ✓ | T-RC01 |
| `RC_NOT_DRAFT` | 409 | DRAFT 아닌 버전 수정 | INV-RC-2 | ✓ | T-RC01 |
| `RC_INVALID_STEP_ORDER` | 422 | 단계 seq 불연속·step_code 중복 | INV-RC-1 | ✓ | T-RC01 |
| `RC_INVALID_SPEC` | 422 | 허용 오차 범위·IPC lsl/usl·연속 한도 오류 | INV-RC-3, -4 | ✓ | T-RC01 |
| `RC_INVALID_HOLD_RULE` | 422 | 보관 규칙 from/to·시간·경고 비율 오류 | INV-RC-5 | ✓ | T-RC01 |
| `RC_INVALID_STATE` | 409 | 현재 상태에서 불가한 전이 | 06 §4 | ✓ | T-RC02 |
| `RC_SELF_APPROVAL` | 409 | 승인자 = 작성자·마지막 수정자 | INV-RC-7 | ✓ | T-RC02 |
| `RC_NOT_APPROVED` | 409 | APPROVED 아닌 버전 유효화 | INV-RC-9 | ✓ | T-RC02 |
| `RC_UNKNOWN_MATERIAL` 🆕 | 422 | 원료 코드가 RC 사본에 없거나 비활성 | INV-RC-11 | ✓ | T-RC01 (D05) |
| `RC_UNKNOWN_EQUIPMENT_CLASS` 🆕 | 422 | 설비 등급이 RC 사본에 없거나 비활성 | INV-RC-11 | ✓ | T-RC01 (D05) |

### BT 배치실행

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `BT_NO_EFFECTIVE_RECIPE` | 409 | 제품에 EFFECTIVE 레시피 없음 | INV-BT-1 | ✓ | T-BT01 |
| `BT_INVALID_QTY` | 422 | 계획 수량 ≤ 0 | INV-BT-5 | ✓ | T-BT01 |
| `BT_INVALID_STATE` | 409 | 배치 상태상 불가(발행 후 취소, 종결 배치 명령 등) | INV-BT-4, 06 §1 | ✓ | T-BT01 |
| `BT_SEQUENCE_VIOLATION` | 409 | 직전 단계 미완료 착수 | INV-BT-6 | ✓ | T-BT02 |
| `BT_BATCH_ON_HOLD` | 409 | 보류 중 착수·완료·확인 | INV-BT-7 | ✓ | T-BT02 |
| `BT_INVALID_STEP_STATE` | 409 | 단계 상태상 불가(진행 중 단계 재착수, 병렬 단계 등) | INV-BT-12, 06 §2 | ✓ | T-BT02 |
| `BT_RECORDS_INCOMPLETE` | 422 | 완료에 필요한 기록(params·수율) 누락 | INV-BT-8, -21 | ✓ | T-BT02 |
| `BT_CONCURRENT_MODIFICATION` | 409 | 동시 수정 경합에서 짐 | INV-BT-12, -13 | ✓ | T-BT03 |

### MT 원료

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `MT_LOT_EXISTS` | 409 | LOT 번호 중복 | — | ✓ | T-MT01 |
| `MT_RECEIPT_INCOMPLETE` 🆕 | 422 | 입고 필수 항목 누락 | INV-MT-6 | ✓ | T-MT01 |
| `MT_INVALID_STATE` | 409 | LOT 상태상 불가 | 06 §5 | ✓ | T-MT01 |
| `MT_RETEST_AFTER_EXPIRY` 🆕 | 422 | 새 재시험일이 사용기한 이후 | 06 §5 | ✓ | T-MT01 |
| `MT_LOT_NOT_ELIGIBLE` 🆕 | 409 | 포장재 LOT 사용 불가(포장 단계 완료 시) — `blockReasons`에 아래 사유 | INV-MT-7, INV-BT-18 | ✓ | T-GN01 |

`LotEligibility` 사유 코드(`blockReasons[].code`, 최상위 코드는 `DP_LOT_NOT_ELIGIBLE` 또는 `MT_LOT_NOT_ELIGIBLE`): `NOT_RELEASED`, `RETEST_DATE_PASSED`, `EXPIRED`, `INSUFFICIENT_QTY`, `WRONG_MATERIAL` (INV-MT-2).

### DP 칭량

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `DP_LOT_NOT_ELIGIBLE` | 409 | 스캔 LOT 사용 불가 + `alternatives` | INV-DP-2 | ✓ `dispensing.scan.BLOCKED` | T-DP01 |
| `DP_SCALE_NOT_READY` | 409 | 저울 점검 없음·FAIL·청소 상태 불가 | INV-DP-3, INV-EQ-5 | ✓ | T-DP01 |
| `DP_OUT_OF_TOLERANCE` | 422 | 칭량값이 허용 오차 밖(재칭량) | INV-DP-4 | ✓ | T-DP01 |
| `DP_DISPENSE_INCOMPLETE` | 409 | 칭량 단계 완료 시 미완료 지시 있음 | INV-DP-8 | ✓ | T-DP01 |
| `DP_INVALID_STATE` 🆕 | 409 | 완료·취소된 지시에 칭량 | 06 §9 | ✓ | T-DP01 |

### EQ 설비청소

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `EQ_CODE_EXISTS` 🆕 | 409 | 설비 코드 중복 | — | ✓ | T-EQ01 |
| `EQ_NOT_CLEAN` | 409 | 설비·실이 CLEAN 아님 | INV-EQ-1, -6 | ✓ | T-EQ01 |
| `EQ_CLEAN_EXPIRED` | 409 | 청소 유효기간(CEHT) 경과 | INV-EQ-1 | ✓ | T-EQ01 |
| `EQ_OUT_OF_SERVICE` | 409 | 정비 중 | INV-EQ-1 | ✓ | T-EQ01 |
| `EQ_SAME_PERSON_VERIFY` | 409 | 청소·클리어런스 확인자 = 수행자 | INV-EQ-4 | ✓ | T-EQ01 |
| `EQ_INVALID_STATE` 🆕 | 409 | 사용 중 설비의 청소 기록·정비 전환 | 06 §6 | ✓ | T-EQ01 |
| `EQ_WRONG_EQUIPMENT_CLASS` | 409 | 레시피 단계 설비 등급과 다름 | INV-EQ-7 | ✓ | T-EQ02 |
| `EQ_IN_USE_BY_OTHER_BATCH` | 409 | 다른 배치 단계가 사용 중 | INV-EQ-9, -12 | ✓ | T-EQ02 |
| `EQ_LINE_CLEARANCE_MISSING` | 409 | 포장 착수 전 라인 클리어런스 없음 | INV-EQ-11 | ✓ | T-EQ02 |
| `EQ_CHECKLIST_INCOMPLETE` | 422 | 클리어런스 체크리스트 미완 | INV-EQ-11 | ✓ | T-EQ02 |

### HT 보관시간

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `HT_HOLD_TIME_EXCEEDED` | 409 | 보관 시간 초과, 예외 승인 없음 | INV-HT-3 | ✓ | T-HT01 |
| `HT_NOT_EXCEEDED` | 409 | 초과 전 예외 승인 시도 | INV-HT-4 | ✓ | T-HT01 |
| `HT_DEVIATION_REQUIRED` | 422 | 예외 승인에 일탈 ID 없음 | INV-HT-4 | ✓ | T-HT01 |
| `HT_INVALID_STATE` 🆕 | 409 | 정지·이미 승인된 시계에 명령 | 06 §7 | ✓ | T-HT01 |

### QC 품질IPC

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `QC_STEP_NOT_IN_PROGRESS` | 409 | 단계가 IN_PROGRESS 아님 | INV-QC-1 | ✓ | T-QC01 |
| `QC_UNKNOWN_TEST` | 422 | 스냅샷에 없는 시험 항목 | INV-QC-2 | ✓ | T-QC01 |
| `QC_VALUE_OUT_OF_PHYSICAL_RANGE` 🆕 | 422 | 물리적으로 불가능한 값(예: 무게 ≤ 0) — 규격 밖(FAIL)과 다름 | INV-QC-6 | ✓ | T-QC01 |

### DV 일탈

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `DV_INVALID_STATE` | 409 | 일탈 상태상 불가 | 06 §3 | ✓ | T-DV02 |
| `DV_NOT_ASSIGNEE` 🆕 | 409 | 조사 담당자가 아닌 사람의 조사 입력·제출 | INV-DV-7 | ✓ | T-DV02 |
| `DV_INVESTIGATION_INCOMPLETE` | 422 | 근본 원인·영향 평가·CAPA 누락 | INV-DV-7 | ✓ | T-DV02 |
| `DV_SELF_APPROVAL` | 409 | 종결 서명자 = 조사 담당자 | INV-DV-8 | ✓ | T-DV02 |
| `DV_NO_ACTIVE_HOLD` | 409 | 해제할 보류 없음 | INV-DV-9 | ✓ | T-DV02 |

### RV 검토출하

| 코드 | HTTP | 의미 | 근거 | 감사 | 작업 |
|---|---|---|---|---|---|
| `RV_BATCH_NOT_COMPLETED` | 409 | 배치가 COMPLETED 아님 | INV-RV-3 | ✓ | T-RV01 |
| `RV_INVALID_STATE` | 409 | 이미 시작·결정된 검토, 이미 확인한 항목 | 06 §8 | ✓ | T-RV01 |
| `RV_OPEN_DEVIATION_EXISTS` | 409 | 미종결 일탈 있음 | INV-RV-7 | ✓ `review.decision.BLOCKED` | T-RV02 |
| `RV_UNACKNOWLEDGED_EXCEPTIONS` | 409 | 미확인 예외 있음 | INV-RV-4, -7 | ✓ | T-RV02 |
| `RV_BATCH_ON_HOLD` | 409 | 배치 보류 중 | INV-RV-7 | ✓ | T-RV02 |
| `RV_SIGNATURE_INVALID` | 409 | 서명 검증 실패 있음 | INV-RV-6, -7 | ✓ | T-RV02 |
| `RV_NOT_INDEPENDENT` | 409 | 결정자가 해당 배치 수행자·확인자 | INV-RV-10 | ✓ | T-RV02 |

### LS LineSim연동 (HTTP 오류가 아니라 수신 로그 결과 코드)

| 결과 코드 | 의미 | 근거 | 작업 |
|---|---|---|---|
| `ACCEPTED` | 번역·도메인 명령 성공 | INV-LS-2 | T-LS01 |
| `DUPLICATE` | 이미 받은 외부 이벤트 ID | INV-LS-1 | T-LS01 |
| `LS_UNKNOWN_EVENT_TYPE` 🆕 | 번역 규칙 없는 외부 이벤트 | INV-LS-2 | T-LS01 |
| `REJECTED: <도메인 코드>` | 도메인 차단(예 `REJECTED: BT_SEQUENCE_VIOLATION`) | INV-LS-2 | T-LS01 |

`POST /api/v1/linesim/events`는 배열 처리 결과를 200으로 돌려준다(건별 결과). 요청 자체 형식 오류만 400.

---

## 5. 집계

| 구분 | 개수 |
|---|---|
| 기존(작업 문서) 코드 | 57 |
| D04 신규 🆕 HTTP 코드 | 16 |
| D05 신규 🆕 HTTP 코드 | 2 |
| **HTTP 코드 합계** | **75** |
| HTTP 400 / 401 / 403 / 404 / 409 / 422 / 500 | 2 / 3 / 2 / 1 / 47 / 19 / 1 |
| LS 수신 결과 코드(HTTP 아님) | 4 (신규 `LS_UNKNOWN_EVENT_TYPE` 포함) |
