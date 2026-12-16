# T-EQ01 — 설비 · 실 · 저울 마스터 · 청소 상태와 유효기간 · 저울 일상 점검

| 항목 | 내용 |
|---|---|
| 도메인 | EQ 설비청소 (지원) |
| 주차 | W4 (2일차) — 칭량(T-DP01)이 저울 점검을 쓰므로 기획서 5주차에서 일부 앞당김 |
| 브랜치 | `feat/T-EQ01-equipment-cleaning` |
| 선행 | T-AU01, T-ID01 |
| 요구사항 | REQ-EQ-001, REQ-DP-004, REQ-EQ-005 |
| 관련 시나리오 | ⑤ 청소 만료 설비 (데이터), ① (저울 점검 유효) |

## 1. 목표
설비·실·저울의 청소 상태와 유효기간을 기록하고(수행 + 확인), 저울 일상 점검을 기록한다. **"이 설비/저울을 지금 쓸 수 있는가"** 조회 포트를 제공한다.

## 2. 도메인 규칙
- 청소 상태: `DIRTY → CLEAN`(청소 기록, 수행자+확인자) → `IN_USE`(배치 단계 착수 시, T-EQ02) → `DIRTY`(단계 완료 시). 정비 상태 `ACTIVE ↔ OUT_OF_SERVICE`는 별도 축 — `IN_USE` 중 정비 전환 금지(`EQ_INVALID_STATE`), **정비 복귀 시 DIRTY 강제**. 실(room)의 저장 상태는 CLEAN·DIRTY, IN_USE는 소속 설비로 계산 표시. DEHT 초과는 스케줄러가 1회 플래그 + `DirtyHoldExceeded` 발행 (D04, `docs/design/06-state-machines.md` §6)
- INV-EQ-1: 사용 가능 = `CLEAN` ∧ `now < clean_expires_at` ∧ 설비 상태 `ACTIVE`(정비중 아님). 사유: `EQ_NOT_CLEAN`, `EQ_CLEAN_EXPIRED`, `EQ_OUT_OF_SERVICE`.
- INV-EQ-2: 청소 유효기간(CEHT, Clean Equipment Hold Time)·미청소 허용시간(DEHT, Dirty Equipment Hold Time)은 설비 등급(class)별 설정값. `clean_expires_at = cleaned_at + CEHT`. (D03 수정: 이전 문구의 DEHT/CHT 혼동 정정)
- INV-EQ-3: `DIRTY` 상태로 DEHT 초과 → 경고 플래그(`DIRTY_HOLD_EXCEEDED`) — 이후 청소해도 기록에 남음(검토 예외 후보).
- INV-EQ-4: 청소 기록 확인자 ≠ 수행자.
- INV-EQ-5: 저울 사용 가능 = 사용 가능(INV-EQ-1) ∧ 당일 점검 `PASS` ∧ `now < check.expires_at`. 점검: 표준 분동 측정값이 허용 범위(예: ±0.1%) 밖이면 `FAIL` → 사용 불가.
- INV-EQ-6: 실(room)에도 같은 청소 규칙. 설비 사용 가능 판정에 소속 실 상태 포함.

## 3. 시스템 설계
- 애그리거트: `Equipment`(저울 포함, class로 구분), `Room`
- 제공 포트:
  ```go
  type EquipmentReadiness interface {
      Check(ctx, equipmentID uuid.UUID, requiredClass string, at time.Time) ([]BlockReason, error)
      CheckScale(ctx, scaleID uuid.UUID, at time.Time) ([]BlockReason, error)
  }
  ```
- 구독(T-EQ02에서 연결): `StepStarted` → IN_USE, `StepCompleted` → DIRTY
- 감사 action: `equipment.cleaning.recorded`, `equipment.scale_check.recorded`, `equipment.status.changed`

## 4. DB — `0012_eq_equipment.up.sql`
D05의 `equipment.equipment`, `room`, `cleaning_log`, `scale_check` + `equipment.equipment_class(class, name, ceht_minutes, deht_minutes, active, version)` (D05: `class_policy` 대체, CEHT/DEHT 정정. 등록·변경 시 `EquipmentClassRegistered/Updated` 발행 → RC 사본, 재동기화용 `EquipmentClassCatalog.ListAll`). 상태 컬럼은 `service_state`·`cleaning_state`(D05 결정 1). 상세 `docs/design/08-erd.md` §9
시드: 실 4(칭량실, 과립실, 타정실, 포장실), 설비 7(저울 2 — 정밀·대형, 혼합기, 유동층 과립건조기, 타정기, 코팅기, 블리스터 포장기). **청소 만료된 혼합기 1대**(시나리오 ⑤), 점검 안 된 저울 1대.

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/equipment/domain/{equipment,room,cleaning,scale_check,readiness}.go` | 판정 순수 함수 |
| `internal/equipment/app/{record_cleaning,record_scale_check,set_status,queries,ports}.go` | |
| `internal/equipment/adapter/{pg,http}/*.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| GET | `/api/v1/equipment/equipment?room=&class=` | 로그인 | 200 (readiness 계산 포함) | |
| POST | `/api/v1/equipment/equipment/{id}/cleanings` {kind, performedSig, verifiedSig} | OPERATOR+VERIFIER | 201 | `EQ_SAME_PERSON_VERIFY` |
| POST | `/api/v1/equipment/rooms/{id}/cleanings` | 〃 | 201 | |
| POST | `/api/v1/equipment/scales/{id}/checks` {checkWeight, measured} | OPERATOR | 201 (PASS/FAIL) | |
| POST | `/api/v1/equipment/equipment/{id}/status` {status, reason} | ADMIN | 200 | |

## 7. 화면
- `/op/equipment`: 실별 설비 카드 — 상태(CLEAN 남은 시간 / 만료 빨강 / DIRTY 경과 시간), 바코드로 설비 찾기
- 청소 기록 화면: 수행자 서명 후 확인자가 같은 태블릿에서 로그인 없이 **서명 모달로 재인증**(2인 확인 UX — SG01 모달 재사용)
- 저울 점검 화면: 분동 값 입력 → PASS/FAIL 즉시 표시
- 설비 상세: 청소·점검 이력

## 8. 시험
- 단위: readiness 판정 표, 저울 점검 허용 범위 경계
- 통합: `TestEQ_REQ001_CleanExpiresAfterCEHT`(FakeClock), `TestEQ_SamePersonVerifyBlocked`, `TestEQ_REQDP004_ScaleWithoutTodayCheck_NotReady`
- 화면: 남은 시간 표시, 2인 서명 흐름
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestEQ_REQ005_UsageCleaningCheckHistoryChronological`

## 9. 완료 조건
- [ ] 시드의 만료 혼합기·미점검 저울이 기대 사유로 판정
- [ ] 확인 서명이 수행자와 다른 사용자임을 서버가 강제
- [ ] readiness 포트 공개, 문서화

## 10. 하지 않는 것
단계 착수 게이트 연결·IN_USE/DIRTY 자동 전이·라인 클리어런스(T-EQ02), 설비 정비 관리.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-EQ01 설비·청소·저울 점검.
사용 가능 판정은 설비 + 소속 실 + 저울 점검을 합친 순수 함수로 만들고 사유를 전부 반환해라.
청소 기록의 수행·확인 2인 서명은 SignatureService를 두 번 호출하는 방식으로 구현하되, 같은 사람이면 차단해라.
시드에 시나리오 ⑤용 '청소 만료 혼합기'를 포함하고 주석으로 표시해라.
```
