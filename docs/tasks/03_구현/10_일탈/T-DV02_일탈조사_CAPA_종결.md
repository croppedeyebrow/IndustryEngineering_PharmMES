# T-DV02 — 일탈 조사 · 근본 원인 · CAPA · QA 종결(서명) · 보류 해제

| 항목 | 내용 |
|---|---|
| 도메인 | DV 일탈 (핵심) |
| 주차 | W6 (5일차) |
| 브랜치 | `feat/T-DV02-deviation-closure` |
| 선행 | T-DV01 |
| 요구사항 | REQ-DV-003 |
| 관련 시나리오 | **⑥ 미종결 일탈 출하 차단**의 해소 경로 |

## 1. 목표
QA가 일탈을 조사하고 근본 원인·영향 평가·CAPA를 기록한 뒤 전자 서명으로 종결한다. 보류를 건 일탈은 QA 판단으로 보류를 해제할 수 있다.

## 2. 도메인 규칙
- 상태: `OPEN → UNDER_INVESTIGATION → PENDING_APPROVAL → CLOSED`, `PENDING_APPROVAL → UNDER_INVESTIGATION`(반려, 사유)
- INV-DV-7: 조사 착수 시 담당자 지정. 승인 요청 전 필수: 근본 원인, 제품 영향 평가(`NO_IMPACT / IMPACT_ASSESSED / BATCH_REJECT_RECOMMENDED`), CAPA(최소 1개 또는 "불필요 + 근거").
- INV-DV-8: 종결 = QA `APPROVED` 서명, 서명자 ≠ 조사 담당자.
- INV-DV-9: 보류 해제 요청은 QA만, 사유 + `APPROVED` 서명. **종결 전 해제 가능**(조사 중 생산 재개 판단) — 단 출하는 종결 전 불가(T-RV02).
- INV-DV-10: 종결 시 `DeviationClosed` 발행. 보류가 아직 걸려 있으면 같은 tx에서 `BatchHoldReleaseRequested`도 발행.

## 3. 시스템 설계
- 발행: `DeviationInvestigationStarted`, `DeviationClosed`, `BatchHoldReleaseRequested`
- 사용: `SignatureService`
- 제공(RV용): `DeviationQuery.OpenByBatch(batchID)` 
- 감사 action: `deviation.investigation_started|updated|submitted|rejected|closed`, `deviation.hold_release_requested`

## 4. DB — `0018_dv_closure.up.sql`
- `deviation.deviation`: `assignee_id, root_cause, impact_assessment, closed_sig_id, closed_at`
- `deviation.capa(id, deviation_id, kind check (kind in ('CORRECTIVE','PREVENTIVE')), description, owner, due_date, status)`

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/deviation/domain/lifecycle.go` | D04 상태 표 |
| `internal/deviation/app/{start_investigation,update_investigation,submit,reject,close,request_hold_release}.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/deviation/deviations/{id}/investigation` {assigneeId} | QA | 200 | `DV_INVALID_STATE` |
| PUT | `/api/v1/deviation/deviations/{id}/investigation` {rootCause, impact, capas[]} | 담당자 | 200 | |
| POST | `/api/v1/deviation/deviations/{id}/submit` | 담당자 | 200 | `DV_INVESTIGATION_INCOMPLETE` |
| POST | `/api/v1/deviation/deviations/{id}/reject` {reason} | QA | 200 | |
| POST | `/api/v1/deviation/deviations/{id}/close` {signature} | QA | 200 | `DV_SELF_APPROVAL` |
| POST | `/api/v1/deviation/deviations/{id}/release-hold` {signature} | QA | 200 | `DV_NO_ACTIVE_HOLD` |

## 7. 화면 (`/qa/deviations/{id}`)
- 단계 표시줄(OPEN → 조사 → 승인 대기 → 종결)
- 조사 폼: 근본 원인(텍스트), 영향 평가(선택), CAPA 목록(추가/삭제)
- [보류 해제] [승인 요청] [반려] [종결] — 상태·역할에 따라 노출, 서명 모달
- 일탈 이력(EntityTrailDrawer)

## 8. 시험
- 단위: 상태 표 전체
- 통합: `TestDV_REQ003_CloseRequiresCompleteInvestigation`, `TestDV_SelfApprovalBlocked`, `TestDV_CloseReleasesHold_ViaEvent`, `TestDV_ReleaseHoldBeforeClose_BatchResumes`
- 화면: 버튼 노출 규칙, 필수 입력

## 9. 완료 조건
- [ ] 시나리오 ③ 이어서: 조사 → 종결 → 보류 해제 → 다음 단계 착수 성공
- [ ] `OpenByBatch` 포트 공개 (T-RV02 사용)

## 10. 하지 않는 것
CAPA 진행 추적·효과성 검증, 일탈 유사 사례 검색.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-DV02 일탈 종결.
D04 Deviation 상태 표를 표 기반 시험으로 옮긴 뒤 구현해라.
보류 해제는 BT에 직접 쓰지 말고 BatchHoldReleaseRequested 이벤트로 요청해라.
종결 서명의 대상 스냅샷에 조사 내용(근본 원인·영향·CAPA)이 모두 포함되게 해라.
```
