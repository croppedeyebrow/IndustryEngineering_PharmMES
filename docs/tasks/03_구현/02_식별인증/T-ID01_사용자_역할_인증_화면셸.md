# T-ID01 — 사용자 · 역할 · 로그인 · 재인증 · 역할별 화면 셸

| 항목 | 내용 |
|---|---|
| 도메인 | ID 식별인증 (일반) |
| 주차 | W2 (3일차) |
| 브랜치 | `feat/T-ID01-identity-auth` |
| 선행 | T-AU01 |
| 요구사항 | REQ-ID-001, REQ-ID-002, REQ-ID-003, NFR-SEC-001, REQ-ID-004, REQ-ID-005, REQ-AU-006, NFR-SEC-002 |
| 관련 시나리오 | 전체 (모든 행동의 귀속성) |

## 1. 목표
4개 역할 사용자가 로그인하고, 역할에 맞는 메뉴만 보며, 모든 API가 인증·역할 검사를 거친다. 서명용 **재인증** 포트를 SG에 제공한다.

## 2. 도메인 규칙
- INV-ID-1: 역할 ∈ {OPERATOR, VERIFIER, QA, ADMIN}. 한 사용자 복수 역할 가능.
- INV-ID-2: 비밀번호 5회 연속 실패 → 30분 잠금. 성공 시 카운트 초기화.
- INV-ID-3: 세션 유휴 15분 만료(설정), 로그아웃 시 즉시 폐기.
- INV-ID-4: 사용자는 삭제하지 않고 `DISABLED` (감사 귀속 유지). 로그인 ID 재사용 금지.
- INV-ID-5: 재인증 실패도 실패 카운트에 포함.

## 3. 시스템 설계
- 제공 포트: `Authenticator.Reauthenticate(ctx, userID, password) error` (SG가 사용), `UserDirectory.Get(id)`(표시 이름 조회)
- 인증 방식: 서버 세션 + HttpOnly·SameSite=Strict 쿠키 (ADR에 기록; JWT 대비 즉시 폐기 쉬움)
- 미들웨어: `RequireAuth`, `RequireRole(roles...)` → 요청 컨텍스트에 `Actor{ID, Roles}` (AU가 사용)
- 비밀번호 해시: argon2id
- 감사 action: `identity.user.created|disabled|role_changed`, `identity.session.login|login_failed|logout|locked`

## 4. DB — `0004_id_identity.up.sql`
```sql
identity.app_user(id uuid pk, login_id text unique not null, display_name text not null,
  password_hash text not null, state text check (state in ('ACTIVE','DISABLED')),  -- D05 결정 1: state
  failed_count int default 0, locked_until timestamptz, version int default 1, created_at timestamptz)
identity.user_role(user_id uuid references identity.app_user, role text check (...), primary key(user_id, role))
identity.session(id bytea pk, user_id uuid, created_at, last_seen_at, expires_at, revoked_at)
```
시드: `admin`, `op1`, `op2`, `ver1`, `qa1`, `qa2` (비밀번호는 `.env`의 시드 값, 저장소에 평문 커밋 금지)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/identity/domain/user.go` | User 애그리거트, 잠금·실패 규칙 |
| `internal/identity/domain/password.go` | 해시 포트 인터페이스 |
| `internal/identity/app/{commands,queries,ports}.go` | Login, Logout, CreateUser, ChangeRoles, Reauthenticate |
| `internal/identity/adapter/pg/*.go` | 리포지토리, 세션 저장 |
| `internal/identity/adapter/http/{handlers,middleware}.go` | 로그인 API, RequireAuth/RequireRole |
| `internal/identity/adapter/crypto/argon2.go` | 해시 구현 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 | 실패 코드 |
|---|---|---|---|---|
| POST | `/api/v1/identity/login` | 누구나 | 204 + 쿠키 | `ID_INVALID_CREDENTIALS`, `ID_ACCOUNT_LOCKED` |
| POST | `/api/v1/identity/logout` | 로그인 | 204 | — |
| GET | `/api/v1/identity/me` | 로그인 | 200 {id, name, roles} | 401 |
| POST | `/api/v1/identity/users` | ADMIN | 201 | `ID_LOGIN_ID_TAKEN` |
| PUT | `/api/v1/identity/users/{id}/roles` | ADMIN (사유 필수) | 200 | `AU_REASON_REQUIRED` |
| POST | `/api/v1/identity/users/{id}/disable` | ADMIN (사유 필수) | 200 | — |

## 7. 화면
- `/login` 로그인 페이지 (잠금 메시지, 남은 시도 표시 안 함 — 정보 노출 방지)
- `web/src/app/AppShell.tsx`: 상단 바(사용자·역할·서버 시각 표시·로그아웃), 역할별 메뉴
- `web/src/app/RequireRole.tsx`: 라우트 가드
- `/admin/users`: 사용자 목록·생성·역할 변경(사유 입력)·비활성화
- 세션 만료 시 401 → 로그인으로 이동 후 원래 경로 복귀

## 8. 시험
- 단위: 잠금 규칙 표 시험, 비활성 사용자 로그인 거부
- 통합/API: `TestID_REQ002_LocksAfterFiveFailures`, `TestID_REQ001_RoleGuard_Returns403`, `TestID_REQ003_ReauthFailure_CountsTowardLock`, 로그인·로그아웃 감사 기록
- 화면: 역할별 메뉴 노출, 가드 리다이렉트
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestID_REQAU006_UserRoleChanges_Audited`, `TestID_REQ004_LoginIdNeverReused_UserNotDeletable`(+ `inspection-accounts.md`), `TestID_REQ005_ForbiddenCommand_BlockedAudited`

## 9. 완료 조건
- [ ] 모든 `/api/v1/*`(로그인 제외)가 인증 없으면 401 — 라우트 목록 전수 시험(`TestID_NFRSEC001_AllRoutesRequireAuth`)
- [ ] 역할 변경·비활성화에 사유 필수, 감사 기록
- [ ] 비밀번호·세션 ID가 로그·감사에 남지 않음

## 10. 하지 않는 것
전자 서명(T-SG01), SSO, 비밀번호 정책 UI.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-ID01 식별인증.
서버 세션 + HttpOnly 쿠키 방식으로 구현하고, Reauthenticate 포트를 SG가 쓸 수 있게 contract/ports.go에 공개해라.
'모든 라우트가 인증을 요구한다'를 라우터에 등록된 경로를 순회하는 시험으로 증명해라.
```
