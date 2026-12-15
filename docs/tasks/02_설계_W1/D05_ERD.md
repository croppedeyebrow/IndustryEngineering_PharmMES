# D05 — ERD 초안 (컨텍스트별 스키마)

| 항목 | 내용 |
|---|---|
| 주차 | W1 (4일차) |
| 브랜치 | `docs/D05-erd` |
| 산출물 | `docs/design/08-erd.md` (컨텍스트별 mermaid erDiagram) |
| 선행 | D03, D04 |

## 1. 목표
컨텍스트별 스키마와 테이블을 확정한다. 각 구현 작업의 "DB" 칸이 이 ERD의 부분집합이 된다.

## 2. 설계 원칙 (C03 §4 재확인)
- 스키마 = 컨텍스트, 교차 스키마 FK 없음 (UUID만 저장)
- 애그리거트 루트에 `version int not null default 1`
- 상태 `text + CHECK`, 시간 `timestamptz`
- 배치 스냅샷: 레시피 내용은 `batch.batch.recipe_snapshot jsonb` + 단계는 `batch.step` 행으로 펼침

## 3. 테이블 초안

> **확정본: `docs/design/08-erd.md`.** 아래 초안과 다르면 확정본이 우선. 주요 변경: 상태 컬럼 `state` 통일, RC 사본 테이블(원료·설비 등급) + 동기화 이벤트, `equipment.equipment_class`(CEHT/DEHT), `material.lot_transaction`, 포장 LOT·포장재 사용 테이블, `audit.chain_head`, 운영 테이블 보존 기간, archtest R8.

| 스키마 | 테이블 | 핵심 컬럼 | 작업 |
|---|---|---|---|
| platform | outbox | id, aggregate_type, aggregate_id, event_type, payload jsonb, occurred_at, published_at | T-PL02 |
| platform | inbox_dedup | consumer, event_id (PK 복합) | T-PL02 |
| platform | idempotency_key | key, actor_id, request_hash, status_code, response jsonb, created_at | T-PL02 |
| audit | audit_entry | seq bigserial, occurred_at, actor_id, actor_role, context, action, entity_type, entity_id, batch_id, before jsonb, after jsonb, reason, request_id, prev_hash bytea, hash bytea | T-AU01 |
| audit | chain_checkpoint | seq, hash, created_at | T-AU02 |
| identity | app_user | id, login_id unique, display_name, password_hash, status, failed_count, locked_until, version | T-ID01 |
| identity | user_role | user_id, role (PK 복합) | T-ID01 |
| identity | session | id, user_id, created_at, expires_at, revoked_at | T-ID01 |
| signature | signature | id, signer_id, meaning, reason, target_type, target_id, target_hash, signed_at | T-SG01 |
| recipe | master_recipe | id, product_code, name, version | T-RC01 |
| recipe | recipe_version | id, recipe_id, version_no, state, created_by, approved_by, approved_sig_id, effective_at | T-RC01/02 |
| recipe | recipe_step | id, recipe_version_id, seq, unit_procedure, step_code, name, equipment_class, requires_verification, params jsonb | T-RC01 |
| recipe | recipe_material | recipe_version_id, material_code, target_qty, uom, tolerance_pct, step_code | T-RC01 |
| recipe | recipe_ipc_spec | recipe_version_id, step_code, test_code, lsl, usl, uom, sample_size, consecutive_limit | T-RC01 |
| recipe | recipe_hold_rule | recipe_version_id, from_step_code, to_step_code, max_minutes, warn_pct | T-RC01 |
| batch | batch | id, batch_no unique, product_code, recipe_version_id, recipe_snapshot jsonb, state, hold_state, planned_qty, version, created_at | T-BT01 |
| batch | step | id, batch_id, seq, step_code, state, equipment_id, started_at/by, completed_at/by, version | T-BT01/02 |
| batch | batch_hold | id, batch_id, reason_type, reason_ref_id, placed_at, released_at | T-DV01 |
| batch | batch_event | seq, batch_id, event_type, payload, occurred_at | T-BT04 |
| batch | batch_no_counter | product_code, year, last_no | T-BT01 |
| material | material | code, name, type(API/EXCIPIENT/PACKAGING) | T-MT01 |
| material | material_lot | id, material_code, lot_no unique, status, retest_date, expiry_date, qty_on_hand, uom, version | T-MT01 |
| dispensing | dispense_order | id, batch_id, step_id, material_code, target_qty, tolerance_pct, state | T-DP01 |
| dispensing | dispense_record | id, order_id, lot_id, scale_id, gross, tare, net, source(SCALE/MANUAL), manual_reason, verified_by, recorded_at | T-DP01 |
| equipment | equipment | id, code, class, room_id, clean_state, cleaned_at, clean_expires_at, dirty_since, dirty_expires_at, version | T-EQ01 |
| equipment | room | id, code, clean_state, clean_expires_at, version | T-EQ01 |
| equipment | cleaning_log | id, target_type, target_id, kind, performed_by, verified_by, at | T-EQ01 |
| equipment | scale_check | id, scale_id, check_weight, measured, result, at, expires_at | T-EQ01 |
| equipment | line_clearance | id, room_id, batch_id, checklist jsonb, performed_by, verified_by, at | T-EQ02 |
| holdtime | hold_clock | id, batch_id, from_step_code, to_step_code, started_at, deadline_at, warn_at, state, exception_sig_id | T-HT01 |
| quality | ipc_result | id, batch_id, step_id, test_code, sample_no, value, verdict, recorded_by, recorded_at | T-QC01 |
| deviation | deviation | id, dev_no unique, batch_id, source_type, source_key unique, severity, state, title, description, root_cause, capa, closed_sig_id, version | T-DV01/02 |
| genealogy | link | id, from_type, from_id, to_type, to_id, qty, uom, created_at | T-GN01 |
| linesim | received_event | event_id PK, source, payload, received_at, processed_at, result | T-LS01 |
| review | batch_review | batch_id PK, state, exception_count, total_record_count, decided_sig_id, decision | T-RV01/02 |
| review | review_item | id, batch_id, kind, ref_type, ref_id, severity, summary, acknowledged_by, acknowledged_at | T-RV01 |

## 4. 해야 할 일
- 위 초안을 컨텍스트별 erDiagram으로 그리고, 컬럼 타입·NULL 여부·제약·인덱스를 확정
- 동시성 관련 제약 명시: `deviation.source_key unique`(일탈 중복 방지), `batch.step` 상태 전이 시 `WHERE state='READY' AND version=$v`
- 감사 원장 행 크기·증가량 추정(배치당 감사 행 수)

## 5. 완료 조건
- [ ] 스키마 15개(LS·RV 포함) erDiagram
- [ ] 모든 unique·check 제약과 인덱스 목록
- [ ] D04 상태 값이 CHECK 제약과 일치

## 6. AI 지시문
```
(C01 §5 공통 머리말)
작업: D05 ERD 확정.
D03, D04 산출물과 이 문서 §3 초안으로 docs/design/08-erd.md를 작성해라.
컨텍스트별 erDiagram + 테이블별 컬럼 표(타입·NULL·기본값·제약·인덱스·설명).
교차 스키마 FK는 금지다. 같은 데이터를 두 컨텍스트가 소유하는 곳이 있으면 지적해라.
```
