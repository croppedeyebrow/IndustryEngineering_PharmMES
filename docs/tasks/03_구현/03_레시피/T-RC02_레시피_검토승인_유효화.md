# T-RC02 — 레시피 검토 · QA 승인(서명) · 유효화

| 항목 | 내용 |
|---|---|
| 도메인 | RC 레시피 (지원) |
| 주차 | W2 (5일차) — 밀리면 W3 첫날 |
| 브랜치 | `feat/T-RC02-recipe-approval` |
| 선행 | T-RC01, T-SG01 |
| 요구사항 | REQ-RC-002, REQ-RC-003 |
| 관련 시나리오 | 전체 (승인된 레시피만 배치 생성 가능) |

## 1. 목표
DRAFT 버전을 검토 요청 → QA가 전자 서명으로 승인 또는 반려 → 승인본을 유효화하면 그 제품의 배치는 이 버전으로만 생성된다.

## 2. 도메인 규칙
- 상태: `DRAFT → IN_REVIEW → APPROVED → EFFECTIVE → SUPERSEDED|RETIRED`, `IN_REVIEW → DRAFT`(반려, 사유 필수)
- INV-RC-7: 승인자 ≠ 작성자(마지막 수정자 포함) — `RC_SELF_APPROVAL`.
- INV-RC-8: 승인 = QA의 `APPROVED` 서명, 서명 대상 = 버전 전체 스냅샷.
- INV-RC-9: 제품당 EFFECTIVE 최대 1개. 새 버전 유효화 시 이전 EFFECTIVE → SUPERSEDED (같은 tx).
- INV-RC-10: 이미 생성된 배치는 영향 없음 (BT가 스냅샷을 가짐 — T-BT01에서 시험).

## 3. 시스템 설계
- 사용 포트: `signature.SignatureService.Sign`
- 발행 이벤트: `RecipeVersionApproved`, `RecipeVersionMadeEffective`
- 감사 action: `recipe.version.submitted|rejected|approved|made_effective|superseded|retired`

## 4. DB — `0007_rc_recipe_approval.up.sql`
- `recipe_version`에 `submitted_by, submitted_at, approved_by, approved_sig_id, effective_at, retired_at`
- 부분 유일 인덱스: `unique(recipe_id) where state = 'EFFECTIVE'` (동시 유효화 경쟁의 최종 방어선)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/recipe/domain/version_lifecycle.go` | 상태 기계(D04 표를 그대로) |
| `internal/recipe/app/approval.go` | Submit, Reject, Approve(서명), MakeEffective, Retire |
| `internal/recipe/adapter/http/approval_handlers.go` | |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/recipe/versions/{vid}/submit` | ADMIN | 200 | `RC_INVALID_STATE` |
| POST | `/api/v1/recipe/versions/{vid}/reject` {reason} | QA | 200 | `AU_REASON_REQUIRED` |
| POST | `/api/v1/recipe/versions/{vid}/approve` {signature} | QA | 200 | `RC_SELF_APPROVAL`, `SG_REAUTH_FAILED` |
| POST | `/api/v1/recipe/versions/{vid}/make-effective` | QA | 200 | `RC_NOT_APPROVED` |
| POST | `/api/v1/recipe/versions/{vid}/retire` {reason} | QA | 200 | |

## 7. 화면
- `/qa/recipes/review`: 검토 대기 목록 → 상세(읽기 전용 에디터 + 이전 유효 버전 diff) → [반려(사유)] [승인(SignatureModal, 의미=APPROVED)]
- 승인 후 [유효화] 버튼, 버전 목록에 SignatureBadge
- `/admin/recipes`: 제출 버튼, 반려 사유 표시

## 8. 시험
- 단위: 상태 전이 표 전체(허용·금지)
- 통합: `TestRC_REQ003_SelfApprovalBlocked`, `TestRC_REQ003_ApprovalCreatesSignatureBoundToSnapshot`, `TestRC_OnlyOneEffective_ConcurrentMakeEffective`, `TestRC_ApprovedVersionImmutable`
- 화면: 승인 흐름(모달 → 성공 배지), 반려 사유 필수

## 9. 완료 조건
- [ ] 시드 PRD-A·PRD-B v1을 시드 스크립트에서 제출→승인→유효화까지 진행 (`pwsh scripts/task.ps1 seed` 후 배치 생성 가능 상태)
- [ ] 승인된 버전을 PUT 시도 → 409 + 감사 BLOCKED
- [ ] 서명 Verify로 승인 이후 변경 없음 확인

## 10. 하지 않는 것
레시피 변경 관리(CCR) 워크플로, 다단계 승인.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-RC02 레시피 승인.
D04 RecipeVersion 상태 기계 표를 그대로 표 기반 시험으로 옮긴 뒤 구현해라.
이전 EFFECTIVE를 SUPERSEDED로 바꾸는 것과 새 버전 EFFECTIVE를 같은 tx에서 처리하고,
동시 유효화 경쟁을 부분 유일 인덱스로 막는다는 것을 시험으로 증명해라.
```
