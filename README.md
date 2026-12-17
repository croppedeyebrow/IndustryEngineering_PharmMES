# PharmMES
제약 고형제 생산 실행·전자 배치 기록 MES (식품 확장). 구현 2주차 진행 중.
- 기획: docs/planning/ · 작업 문서: docs/tasks/00_README.md · 진행: docs/tasks/00_진행현황.md · 구조: [ARCHITECTURE.md](ARCHITECTURE.md)

## 실행 방법 (Windows + Docker Desktop, pwsh 7 · Go · Node 22)
1. `Copy-Item .env.example .env` — 로컬 설정(DB는 5433 포트, 비밀번호는 로컬 전용 값)
2. `pwsh scripts/task.ps1 up` — PostgreSQL 16 기동 + DB 역할 준비
3. `pwsh scripts/task.ps1 migrate` — 스키마 15개 적용 (되돌리기: `migrate-down`)
4. `pwsh scripts/task.ps1 check` / `test` — 빠른 검사 / DB 포함 전체 시험
5. `go run ./cmd/mes-api` + `pwsh scripts/task.ps1 web-dev` — API(:8080, `/healthz`·`/readyz`)와 화면 개발 서버
