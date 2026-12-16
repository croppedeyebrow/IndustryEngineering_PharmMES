# T-GN01 — 배치 계보 기록 · 정방향/역방향 추적

| 항목 | 내용 |
|---|---|
| 도메인 | GN 계보 (지원) |
| 주차 | W8 (1~3일차) |
| 브랜치 | `feat/T-GN01-genealogy` |
| 선행 | T-DP01, T-BT02 |
| 요구사항 | REQ-GN-001, REQ-GN-002, REQ-BT-011 |
| 관련 시나리오 | 보조 검증 "추적" (리콜 상황 데모) |

## 1. 목표
원료 LOT 하나로 그것이 들어간 배치·포장 LOT을(정방향), 포장 LOT 하나로 거기 쓰인 원료 LOT·포장재 LOT을(역방향) 즉시 조회한다. "이 부형제 LOT에 문제가 있다 — 어느 제품이 영향받나?"에 답한다.

## 2. 도메인 규칙
- INV-GN-1: 노드 유형: `MATERIAL_LOT`, `BATCH`, `INTERMEDIATE`(과립물·나정·코팅정, 배치+단계), `PACKAGING_LOT`, `PACKAGING_MATERIAL_LOT`.
- INV-GN-2: 링크는 이벤트에서만 생성(멱등, `unique(from, to, source_event_id)`): `MaterialConsumed` → MATERIAL_LOT → BATCH(소비량), `StepCompleted`(중간 산출 단계) → BATCH → INTERMEDIATE, 포장 단계 완료 → `PackagingLotProduced` → BATCH → PACKAGING_LOT, 포장재 소비 → PACKAGING_MATERIAL_LOT → PACKAGING_LOT.
- INV-GN-3: 링크는 추가만(정정은 역링크가 아닌 `voided_by` 표시 + 사유).
- INV-GN-4: 정·역추적 일관성: 정방향에서 A→…→P가 나오면 역방향 P에서 A가 반드시 나온다(시험 속성).

## 3. 시스템 설계
- 저장: 인접 리스트 테이블 + PostgreSQL `WITH RECURSIVE` 조회 (깊이 제한 10, 순환 방지 경로 배열)
- BT 추가: 포장 단계 완료 시 포장 LOT 번호 생성(`<batch_no>-P<n>`) + `PackagingLotProduced` 발행 (BT 작은 변경)
- 포장재 소비: MVP는 포장 단계 기록 입력(포장재 LOT 스캔)으로 `PackagingMaterialConsumed` 발행 — **D03 확정: BT 포장 단계 완료 기록 확장**(포장재 LOT 스캔 + 사용 개수, INV-BT-18). 포장재 LOT은 MT `MaterialLot(kind=PACKAGING)`, 수량 차감은 MT가 이벤트 구독
- 구독: `MaterialConsumed`, `StepCompleted`, `PackagingLotProduced`, `PackagingMaterialConsumed`, `BatchReleased/Rejected`(노드 상태 표시용)
- 감사: 링크 생성은 시스템 행위로 감사(원인 이벤트 ID 포함)

## 4. DB — `0021_gn_genealogy.up.sql`
```sql
genealogy.node(id, node_type, ref_id, label, status, unique(node_type, ref_id))
genealogy.link(id, from_node, to_node, qty, uom, source_event_id, created_at,
  voided_at null, voided_reason null, unique(from_node, to_node, source_event_id))
-- index (from_node), index (to_node)
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/genealogy/domain/{node,link,trace}.go` | 추적 결과 구조(트리), 순환 검사 |
| `internal/genealogy/app/{on_events,trace,ports}.go` | |
| `internal/genealogy/adapter/pg/trace_query.go` | recursive CTE |
| `internal/batch/...` (작은 변경) | 포장 LOT 생성·이벤트 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 |
|---|---|---|---|
| GET | `/api/v1/genealogy/trace/forward?nodeType=MATERIAL_LOT&ref={lotNo}` | QA | 200 트리 + 영향 배치·포장 LOT 목록 |
| GET | `/api/v1/genealogy/trace/backward?nodeType=PACKAGING_LOT&ref={pkgLotNo}` | QA | 200 트리 + 원료 LOT 목록 |

## 7. 화면 (`/qa/genealogy`)
- 검색: LOT 번호(바코드) + 방향 선택
- 결과: 왼쪽→오른쪽 트리 그래프(노드 유형별 아이콘·색, 상태 배지: 출하됨/보류/거부), 아래 요약 표("영향 배치 3, 포장 LOT 7, 출하된 것 2")
- 노드 클릭 → 해당 배치/LOT 상세로 이동
- 결과 CSV 내보내기 (리콜 대응 데모)

## 8. 시험
- 통합: `TestGN_REQ001_ForwardFromMaterialLot`, `TestGN_REQ002_BackwardFromPackagingLot`, `TestGN_EventsIdempotent`, `TestGN_ForwardBackwardConsistency_Property`(시드 배치 여러 개에서 모든 쌍 검증)
- 성능: 배치 200개 합성 계보에서 추적 p95 기록
- 화면: 트리 렌더, 요약 수치
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestBT_REQ011_PackagingComplete_AssignsLotNoAndRecordsMaterials`

## 9. 완료 조건
- [ ] 데모 배치 2개 완료 후 시드 부형제 LOT으로 정방향 → 두 배치의 포장 LOT 모두 표시
- [ ] 정·역 일관성 속성 시험 통과
- [ ] 추적 성능 수치 기록

## 10. 하지 않는 것
일련번호(시리얼라이제이션) 단위 추적(V1), 유통 추적.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-GN01 계보.
링크는 이벤트 구독으로만 생성하고(멱등), 조회는 WITH RECURSIVE로 구현해라.
BT에 포장 LOT 생성을 추가하는 변경은 최소화하고, 포장재 소비 기록을 어디서 받을지 선택지를 제시해 내 결정을 받아라.
정방향·역방향 결과가 서로 일관됨을 속성 시험으로 증명해라.
```
