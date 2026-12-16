# T-SG01 — 전자 서명 핵심 (재인증 · 의미 · 대상 해시 바인딩)

| 항목 | 내용 |
|---|---|
| 도메인 | SG 전자서명 (일반, 오픈 호스트 서비스) |
| 주차 | W2 (4일차) — 레시피 승인(T-RC02)이 서명을 쓰므로 앞당김. 2인 확인·표시는 T-SG02(W7) |
| 브랜치 | `feat/T-SG01-esignature-core` |
| 선행 | T-ID01 |
| 요구사항 | REQ-SG-001, REQ-ID-003, REQ-SG-004, NFR-SEC-002, REQ-SG-002 |
| 관련 시나리오 | ②(예외 승인), ⑥(출하 승인) |

## 1. 목표
어떤 컨텍스트든 `SignatureService.Sign(...)` 한 번으로 **재인증 + 의미 + 서명 대상 기록의 해시**가 묶인 서명 ID를 얻는다. 서명 후 대상 기록이 바뀌면 검증에서 드러난다.

## 2. 도메인 규칙
- INV-SG-1: 의미 ∈ {PERFORMED(수행), VERIFIED(확인), APPROVED(승인)} — 3종(D03 확정). 출하 승인·거부 같은 화면 문구는 `display_meaning`, 검토 예외 "확인함"은 서명이 아니라 감사 기록.
- INV-SG-2: 서명 시 비밀번호 재인증 필수(세션이 살아 있어도). 실패 시 서명 없음 + 실패 카운트.
- INV-SG-3: 서명은 `target_type + target_id + target_hash`에 묶인다. `target_hash`는 서명 시점 대상의 canonical_json SHA-256 (AU의 함수 재사용).
- INV-SG-4: 서명은 수정·삭제 불가 (AU와 같은 트리거).
- INV-SG-5: 의미별 허용 역할 — APPROVED는 QA만, VERIFIED는 VERIFIER/QA, PERFORMED는 OPERATOR 이상. (호출 컨텍스트가 추가 규칙을 걸 수 있음)

## 3. 시스템 설계
- 제공 포트:
  ```go
  type SignatureService interface {
      Sign(ctx, tx, req SignRequest) (SignatureID, error) // 호출자 tx 안에서
      Verify(ctx, sigID, currentTargetHash) (VerifyResult, error)
  }
  type SignRequest struct { SignerID; Password; Meaning; Reason; TargetType; TargetID; TargetSnapshot any }
  ```
- 사용 포트: `identity.Authenticator.Reauthenticate`
- **재인증은 tx 밖에서 먼저** → 성공 시 tx 안에서 서명 행 INSERT (비밀번호 검증이 tx 잠금을 오래 잡지 않게)
- 감사 action: `signature.signed`, `signature.reauth_failed`(BLOCKED)

## 4. DB — `0005_sg_signature.up.sql`
```sql
signature.signature(id uuid pk, signer_id uuid not null, signer_name text not null,
  meaning text check (meaning in ('PERFORMED','VERIFIED','APPROVED')),
  reason text, target_type text not null, target_id text not null, target_hash bytea not null,
  signed_at timestamptz not null)
-- index (target_type, target_id); append-only 트리거
```
`signer_name`을 저장하는 이유: Part 11 §11.50 — 서명 표시에 서명자 이름이 나와야 하며, 나중에 이름이 바뀌어도 당시 이름 유지.

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/signature/domain/signature.go` | 의미·역할 규칙 |
| `internal/signature/app/service.go` | Sign, Verify |
| `internal/signature/adapter/pg/repo.go` | 저장·조회 |
| `internal/signature/adapter/http/handlers.go` | 서명 조회 API |

## 6. API
| 메서드 | 경로 | 역할 | 성공 |
|---|---|---|---|
| GET | `/api/v1/signature/signatures?targetType=&targetId=` | 로그인 | 200 서명 목록(이름·의미·시각·사유·검증 결과) |

서명 생성 전용 API는 없다 — 서명은 항상 업무 명령(레시피 승인, 출하 승인 …)의 본문 `signature` 필드로 들어온다(C03 §5).

## 7. 화면
- `web/src/shared/signature/SignatureModal.tsx`: 의미 표시(읽기 전용), 서명자 이름(현재 사용자), 비밀번호, 사유(필수 여부는 prop), "이 서명은 손 서명과 동등한 법적 효력을 가집니다" 문구
- `web/src/shared/signature/SignatureBadge.tsx`: "승인 — 홍길동 — 2026-12-20 14:03 KST — 사유" 표시 + 검증 실패 시 빨간 경고
- 개발용 데모 페이지 없이, T-RC02 화면에서 처음 사용

## 8. 시험
- 단위: 의미별 역할 규칙 표
- 통합: `TestSG_REQ001_SignatureBoundToTargetHash`, `TestSG_REQ004_Verify_DetectsChangedTarget`, `TestSG_REQID003_WrongPassword_NoSignature_AuditBlocked`, append-only
- 화면: 모달 필수 입력 검증, 배지 표시
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestSG_NFRSEC002_AdminOnlyUserCannotSign`

## 9. 완료 조건
- [ ] 서명 tx가 롤백되면 서명 행도 없음
- [ ] 비밀번호가 어떤 로그·감사·응답에도 없음
- [ ] 서명 표시 형식이 Part 11 §11.50 요소(이름·시각·의미) 포함

## 10. 하지 않는 것
수행자 ≠ 확인자 2인 규칙과 단계 완료 서명 흐름(T-SG02), 생체 인증.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-SG01 전자 서명 핵심.
Sign은 호출 컨텍스트의 tx 안에서 동작하되 재인증은 tx 밖에서 먼저 수행하는 구조로 만들어라.
target_hash 계산은 audit/domain의 canonical_json을 재사용해라(공유 커널).
SignatureModal은 이후 모든 서명 화면이 재사용하므로 props 설계를 먼저 제안해라.
```
