# T-AU02 — 해시 체인 검증기 · 위조 탐지 · DB 권한 강화 · 체크포인트

| 항목 | 내용 |
|---|---|
| 도메인 | AU 감사 (일반) |
| 주차 | W7 (2일차) |
| 브랜치 | `feat/T-AU02-audit-integrity` |
| 선행 | T-AU01 (그리고 2~6주차 동안 쌓인 감사 데이터) |
| 요구사항 | REQ-AU-002, REQ-AU-003, NFR-SEC-003 |
| 관련 시나리오 | **⑦ 감사 기록 직접 수정 후 검증** |

## 1. 목표
누군가 DB에서 감사 행을 고치거나 지우거나 끼워 넣으면, 검증기가 **어느 seq부터 깨졌는지** 정확히 보고한다. 앱 계정으로는 애초에 고칠 수 없다.

## 2. 도메인 규칙
- INV-AU-6: 검증 = genesis부터 순서대로 `hash_i == SHA256(hash_{i-1} || canonical(row_i))` ∧ seq 연속. 첫 불일치 seq와 유형(`MODIFIED`, `GAP`(삭제), `REORDERED/INSERTED`) 보고.
- INV-AU-7: 체크포인트: 매일(또는 N행마다) 마지막 seq·hash를 `audit.chain_checkpoint`에 저장하고 **외부 사본**(파일 `checkpoints/YYYY-MM-DD.json`, 데모에서는 저장소 밖 폴더)으로 내보낸다 — 공격자가 체인 전체를 다시 계산해 덮어쓰는 경우 탐지.
- INV-AU-8: `mes_app` 역할: `audit.*`에 INSERT·SELECT만, UPDATE·DELETE·TRUNCATE 권한 없음 + 트리거(이중 방어). 트리거 비활성화는 superuser만.
- INV-AU-9: 서명 테이블(`signature.signature`)과 `batch.batch_event`도 같은 권한 규칙.

## 3. 시스템 설계
- 검증기: `internal/audit/app/verify.go` — 스트리밍(커서 1만 행 단위), 진행률, 결과 리포트
- CLI: `cmd/audit-verify` (`--from-checkpoint`, `--external-checkpoint path`)
- API: QA·관리자 실행(비동기 작업 아님 — MVP 데이터량에서 동기, 시간 측정 기록)
- 스케줄: 매일 체크포인트 생성(앱 내 ticker)
- 감사 action: `audit.verification.run`(결과 포함), `audit.checkpoint.created`

## 4. DB — `0020_au_hardening.up.sql`
```sql
audit.chain_checkpoint(seq bigint pk, hash bytea, row_count bigint, created_at)
REVOKE UPDATE, DELETE, TRUNCATE ON ALL TABLES IN SCHEMA audit FROM mes_app;
-- signature.signature, batch.batch_event 동일
```
앱 실행 계정이 `mes_app`인지 `/readyz`에서 확인(superuser로 실행 중이면 readiness 실패 — 운영 실수 방지).

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/audit/domain/verify.go` | 체인 검증 순수 로직(행 iterator 입력) |
| `internal/audit/app/{verify,checkpoint}.go` | |
| `cmd/audit-verify/main.go` | CLI |
| `internal/audit/adapter/http/verify_handler.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 |
|---|---|---|---|
| POST | `/api/v1/audit/verifications` | QA, ADMIN | 200 {ok, checkedRows, firstBrokenSeq?, kind?, durationMs} |
| GET | `/api/v1/audit/checkpoints` | QA, ADMIN | 200 |

## 7. 화면 (`/qa/audit/integrity`)
- [무결성 검증 실행] → 결과 카드: 초록 "N행 검증, 이상 없음" / 빨강 "seq 10234에서 변경 탐지 (MODIFIED)" + 해당 행 보기
- 체크포인트 목록

## 8. 시험
- 단위: 변경·삭제·삽입·재정렬 각 유형 탐지
- 통합: `TestAU_REQ002_AppRoleCannotUpdate`(mes_app 커넥션으로 UPDATE → 권한 오류), `TestAU_REQ003_SuperuserTamper_DetectedAtExactSeq`, `TestAU_RecomputedChain_DetectedByExternalCheckpoint`
- 시나리오: `tests/scenarios/s07_audit_tamper_test.go` — 시나리오 ① 실행 → 관리자 커넥션으로 트리거 끄고 한 행 수정 → 검증 → 정확한 seq 보고
- 성능: 10만 행 검증 시간 기록
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestAU_NFRSEC003_AppRolePrivilegesRevoked` + 검사 기록 `docs/test-report/inspection-db-privileges.md`·`inspection-audit-api.md`

## 9. 완료 조건
- [ ] 시나리오 ⑦ 통과
- [ ] 앱이 `mes_app`으로 실행되는 것이 CI에서 확인
- [ ] 검증 시간 측정값 `docs/test-report/audit-integrity.md`

## 10. 하지 않는 것
외부 타임스탬프 기관(RFC 3161), WORM 저장소.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-AU02 감사 무결성.
검증 로직은 DB 없이 시험 가능한 순수 함수(행 iterator 입력)로 만들고, 변경·삭제·삽입·재정렬 4유형을 각각 시험해라.
'공격자가 체인을 처음부터 다시 계산'하는 경우를 외부 체크포인트로 탐지하는 시험을 반드시 포함해라.
```
