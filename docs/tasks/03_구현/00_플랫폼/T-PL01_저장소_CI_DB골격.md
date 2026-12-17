# T-PL01 — CI · Docker DB · 마이그레이션 · HTTP 서버 기동 · testkit

| 항목 | 내용 |
|---|---|
| 도메인 | PL 플랫폼 (일반) |
| 주차 | W2 (1일차) |
| 브랜치 | `chore/T-PL01-repo-skeleton` |
| 선행 | S01 (폴더 구조·모듈 골격·archtest), D08, ADR-002·006 |
| 요구사항 | NFR-SEC-001(기반), D07 공통 시험 도구 |
| 관련 시나리오 | 없음 (모든 시나리오의 바닥) |

## 1. 목표
S00에서 만든 빈 저장소(문서·AI 규칙 파일만 있음)에서 `pwsh scripts/task.ps1 up; pwsh scripts/task.ps1 migrate; pwsh scripts/task.ps1 check`가 로컬(Windows)과 CI(ubuntu)에서 모두 초록불이 되는 상태. 이후 모든 작업이 이 위에 컨텍스트 폴더만 추가한다.

## 2. 도메인 규칙
해당 없음 — 업무 규칙이 없는 기반 작업. 폴더 구조·경계 검사(archtest)는 **S01에서 완료**된 상태를 전제로 하고, 이 작업은 그 위에 실행 기반을 얹는다. archtest가 CI에서 항상 돌게 연결한다.

## 3. 시스템 설계
- 폴더·패키지는 S01이 만든 그대로 사용. 새 파일은 정해진 칸(`internal/platform/db`, `httpx`, `internal/testkit`)에만 추가
- `cmd/mes-api/main.go`: 설정 로드 → DB 풀 → 라우터 → `/healthz`, `/readyz`(DB ping)
- 설정: 환경변수 (`MES_DB_URL`, `MES_HTTP_ADDR`, `MES_ENV`), `.env.example`

## 4. DB
- `docker-compose.yml`: `postgres:16`, 볼륨, 호스트 포트 **5433**(로컬 설치 PostgreSQL 5432와 충돌 — T-PL01 구현 시 확인), 헬스체크. CI도 같은 compose를 `task.ps1 up`으로 띄운다(결정 2)
- 마이그레이션 도구 설치 (golang-migrate — ADR-002)
- 역할 `mes_app`·`mes_migrator`는 **`db/roles.sql`**(멱등, 관리자 계정)을 `task.ps1 up`이 실행해 만든다 — 마이그레이션은 `mes_migrator`로 돌아 역할 생성 권한이 없고 비밀번호를 저장소에 두지 않기 위해(결정 1)
- `0001_pl_init.up.sql`: 스키마 15개 생성(`platform, audit, identity, signature, recipe, batch, material, dispensing, equipment, holdtime, quality, deviation, genealogy, linesim, review`)와 `mes_app` 기본 권한(ALTER DEFAULT PRIVILEGES)
- `.down.sql` 대칭
- `db/seed/` 골격: `pwsh scripts/task.ps1 seed` = `mes-api seed` → `bootstrap.Seed`(지금은 비어 있음, 각 컨텍스트 작업이 앱 명령으로 추가 — 결정 4)

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/platform/db/pool.go` | pgx 풀 생성, 설정 |
| `internal/platform/db/tx.go` | `WithTx(ctx, fn)` 트랜잭션 헬퍼 (모든 명령 서비스가 사용) |
| `internal/platform/httpx/router.go` | 라우터, 요청 ID, 로깅, 패닉 복구 미들웨어 |
| `internal/testkit/db.go` | `NewDB(t)` — 템플릿 DB 복제로 시험별 깨끗한 DB |
| `scripts/task.ps1` | 대상 `up down migrate migrate-down seed check test e2e demo web-dev` (ADR-006, pwsh 7 — Windows·ubuntu 공통) |
| `.golangci.yml` | gofmt, govet, errcheck, staticcheck (경계는 archtest가 담당) |

## 6. API
| 메서드 | 경로 | 성공 |
|---|---|---|
| GET | `/healthz` | 200 `{"status":"ok"}` |
| GET | `/readyz` | 200 / DB 불가 시 503 |

## 7. 화면
- `web/` 골격·경계 ESLint는 S01 완료 상태. 여기서는:
- `web/src/app/`: 라우터(각 `domains/<ctx>/routes` 등록), 빈 레이아웃, `/` → "PharmMES" 헤더 + `/healthz` 상태 표시
- `web/src/shared/api/client.ts`: fetch 래퍼(기본 URL, JSON, 요청 ID 헤더) — problem 처리는 T-PL02

## 8. 시험
- `TestPL_Health_ReturnsOK`, `TestPL_Ready_FailsWithoutDB`
- `TestPL_Testkit_NewDB_IsIsolated` (두 시험 DB가 서로 안 보임)
- CI에서 `internal/archtest`가 실행되는지 확인 (S01 위반 예제로 CI 실패 1회 확인 후 되돌림)
- 화면: 헤더 렌더 시험 1개

## 9. 완료 조건
- [ ] Windows(Docker Desktop)에서 `pwsh scripts/task.ps1 up/migrate/check` 통과
- [ ] GitHub Actions(ubuntu, postgres 서비스 컨테이너)에서 동일 통과
- [ ] `pwsh scripts/task.ps1 migrate-down` 후 다시 `pwsh scripts/task.ps1 migrate` 가능
- [ ] `.gitattributes`로 줄바꿈 고정 (`* text=auto eol=lf`, `*.sql eol=lf`)
- [ ] README에 실행 방법 5줄
- [ ] 기본 브랜치 `master`, 브랜치 보호(CI 필수)

## 10. 하지 않는 것
폴더 구조 변경(S01), outbox·멱등성·에러 모델(T-PL02), 인증(T-ID01), 업무 테이블.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-PL01 저장소·CI·DB 골격.
S01이 만든 골격 위에 docker-compose, 마이그레이션, scripts/task.ps1, CI, /healthz·/readyz, testkit.NewDB를 구현해라. 개발 환경은 Windows 네이티브 + Docker Desktop이고 CI는 ubuntu다.
scripts/task.ps1 대상이 Windows와 ubuntu(pwsh 7) 양쪽에서 동작해야 한다(ADR-006) — 경로·외부 명령 차이가 나는 부분을 먼저 알려라.
폴더 구조는 S01 결과를 그대로 쓰고 새 폴더를 만들지 마라. CI 워크플로에 go test(archtest 포함)·web lint/build/test를 모두 넣어라.
```
