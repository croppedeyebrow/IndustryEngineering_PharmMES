# T-MT01 — 원료 · 원료 LOT · 시험 상태 · 재시험일/사용기한 · 사용 적합성 조회

| 항목 | 내용 |
|---|---|
| 도메인 | MT 원료 (지원) |
| 주차 | W4 (1일차) |
| 브랜치 | `feat/T-MT01-material-lot` |
| 선행 | T-AU01, T-ID01 |
| 요구사항 | REQ-MT-001, REQ-MT-002, REQ-MT-003, REQ-MT-004 |
| 관련 시나리오 | ① 재시험일이 지난 부형제 |

## 1. 목표
원료 LOT을 입고(모의)·판정하고, 어떤 LOT이 **지금 사용 가능한지**를 사유와 함께 답하는 조회 포트를 DP에 제공한다. ERP·LIMS는 모의 API로 대체.

## 2. 도메인 규칙
- 상태: `QUARANTINE → RELEASED | REJECTED`, `RELEASED → REJECTED`, `RELEASED → CONSUMED`(수량 0). **`EXPIRED`는 저장 상태가 아님**(D04 결정 3 — 사용기한·재시험일 경과는 조회 시 계산, `docs/design/06-state-machines.md` §5)
- INV-MT-1: 사용 가능 = `RELEASED` ∧ `now < retest_date` ∧ `now < expiry_date` ∧ `qty_on_hand ≥ 요청량` ∧ 원료 코드 일치.
- INV-MT-2: 재시험일·사용기한 경과는 **조회 시 Clock으로 계산**(D04 확정). 사유 코드: `NOT_RELEASED`, `RETEST_DATE_PASSED`, `EXPIRED`, `INSUFFICIENT_QTY`, `WRONG_MATERIAL`.
- INV-MT-3: 재시험 결과 입력(QA) 시 새 재시험일로 갱신 — 사유·서명 없이 불가(MVP: 사유 필수 + 감사).
- INV-MT-4: 수량 차감은 `MaterialConsumed`·`PackagingMaterialConsumed` 이벤트 처리로만 (멱등, 음수 불가 → 음수가 되면 이벤트 처리 실패로 dead-letter + 경고).
- INV-MT-5: 대체 LOT 후보 = 같은 원료 코드, 사용 가능, **재시험일 빠른 순(FEFO)**.

## 3. 시스템 설계
- 제공 포트:
  ```go
  type LotEligibility interface {
      Check(ctx, lotNo string, materialCode string, qty decimal.Decimal, at time.Time) (Eligibility, error)
      Alternatives(ctx, materialCode string, qty decimal.Decimal, at time.Time, limit int) ([]LotSummary, error)
  }
  ```
- 구독: `MaterialConsumed`(DP) → 수량 차감
- 발행: `MaterialLotReleased`, `MaterialLotRejected`
- 모의 LIMS: `POST /api/v1/material/mock-lims/results` (관리자 전용, 시드·데모용)
- 감사 action: `material.lot.received|released|rejected|retest_updated|consumed`

## 4. DB — `0011_mt_material.up.sql`
```sql
material.material(code pk, name, type check (type in ('API','EXCIPIENT','PACKAGING')), uom, active, version)
  -- D05: 등록·변경 시 MaterialRegistered/MaterialUpdated 발행(RC 사본), 재동기화용 MaterialCatalog.ListAll
material.material_lot(id, material_code, lot_no unique, delivery_name, supplier, manufacturer, manufacturer_lot, state check(...),
  received_at, retest_date date, expiry_date date, qty_received, qty_on_hand numeric check (qty_on_hand >= 0), uom, version)
material.lot_transaction(id, lot_id, kind check in ('RECEIPT','CONSUMPTION'), qty, qty_after, batch_id, source_event_id unique, at)  -- D05: 소비 이력·멱등
-- 상세 docs/design/08-erd.md §7 (상태 컬럼 state — D05 결정 1)
```
시드: 원료 10종(주성분 1~2, 부형제·결합제·붕해제·활택제·코팅제, 포장재 블리스터 필름·알루미늄·카톤). LOT 25개 — **재시험일 지난 부형제 LOT 1개, 격리 1개, 부적합 1개, 사용기한 임박 1개** 포함(시나리오용, 시드 주석에 표시).

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/material/domain/{material,lot,eligibility}.go` | 적합성 판정 순수 함수 (사유 목록 반환) |
| `internal/material/app/{receive,disposition,retest,queries,ports}.go` | |
| `internal/material/adapter/events/consumed_handler.go` | MaterialConsumed 구독 (inbox_dedup) |
| `internal/material/adapter/http/*.go`, `adapter/pg/*.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/material/lots` (입고) | ADMIN | 201 | `MT_LOT_EXISTS` |
| POST | `/api/v1/material/lots/{id}/release` / `reject` {reason} | QA | 200 | `MT_INVALID_STATE` |
| POST | `/api/v1/material/lots/{id}/retest` {newRetestDate, reason} | QA | 200 | `AU_REASON_REQUIRED` |
| GET | `/api/v1/material/lots?material=&usable=true` | 로그인 | 200 (usable 계산 포함) | |
| GET | `/api/v1/material/lots/by-no/{lotNo}/eligibility?material=&qty=` | 로그인 | 200 {usable, reasons[]} | |

## 7. 화면
- `/admin/materials/lots`: LOT 목록(상태, 재시험일 D-day, 사용 가능 여부 배지 — 경과는 빨강), 입고 폼
- `/qa/materials/lots/{id}`: 판정(적합/부적합), 재시험일 갱신(사유), 이력(EntityTrailDrawer)
- 재시험일 임박(7일) 필터

## 8. 시험
- 단위: 적합성 판정 표(사유 조합 전부), FEFO 정렬
- 통합: `TestMT_REQ002_RetestPassed_NotUsable`(FakeClock), `TestMT_ConsumedEvent_Idempotent`, `TestMT_ConsumeBelowZero_DeadLetters`
- 화면: D-day 배지, 판정 흐름
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestMT_REQ001_LotStateTransitions`, `TestMT_REQ003_ReceiptRequiresMandatoryFields`, `TestMT_REQ004_PackagingLotSameEligibilityRules`

## 9. 완료 조건
- [ ] 시드의 시나리오용 LOT 4종이 기대 사유로 판정됨
- [ ] 적합성 조회 포트가 DP에서 쓸 수 있게 `contract/ports.go`에 공개
- [ ] 모의 LIMS가 **모의**임을 API 경로·화면에 명시

## 10. 하지 않는 것
칭량 화면·차단(T-DP01), 창고 위치(WMS), 실제 ERP·LIMS 연동.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-MT01 원료 LOT.
사용 적합성 판정은 domain의 순수 함수로, 모든 실패 사유를 목록으로 반환하게 만들어라(첫 실패에서 멈추지 마라).
재시험일·사용기한 경과는 상태 전이가 아니라 Clock 기준 계산이다 — FakeClock으로 날짜를 넘기는 시험을 작성해라.
시드 데이터에 시나리오 ①용 '재시험일 지난 부형제 LOT'을 반드시 포함하고 주석으로 표시해라.
```
