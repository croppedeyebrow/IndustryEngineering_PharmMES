# PharmMES 아키텍처 지도

> 목적: 사람과 AI가 "새 파일은 어디에 두나"·"무엇을 import해도 되나"를 한 장에서 확인한다.
> 작업: S01 · 상세: [C02 도메인 지도](docs/tasks/01_공통/C02_도메인지도_DDD.md), [C03 코드 구조](docs/tasks/01_공통/C03_아키텍처_코드구조.md), [S01 작업 문서](docs/tasks/00_프로젝트초기설정_아키텍처폴더구조.md)

---

## 1. 한 장 요약

| 층위 | 패턴 | 코드에 드러나는 방식 |
|---|---|---|
| 시스템 | 모듈형 모놀리스 ([ADR-001](docs/adr/ADR-001-architecture-style.md)) | 실행 파일 1개 `cmd/mes-api`, 컨텍스트는 `internal/<ctx>` |
| 경계 | DDD Bounded Context | 컨텍스트 = Go 패키지 트리 = DB 스키마 = 화면 `web/src/domains/<ctx>` |
| 컨텍스트 내부 | 헥사고날 | `domain/`(순수) ← `app/`(유스케이스·필요 포트) ← `adapter/`(pg·http·events) |
| 컨텍스트 간 공개면 | Published Language | `contract/` — 다른 컨텍스트가 import할 수 있는 **유일한** 패키지 |
| 비동기 | Transactional Outbox ([ADR-003](docs/adr/ADR-003-events-realtime.md)) | 이벤트 payload는 `contract/events.go`, 구독은 `adapter/events/` |
| 외부 연동 | ACL | 외부 형식은 `internal/linesim` 밖으로 나가지 않음 |
| 조립 | Composition Root, 수동 DI | **`internal/bootstrap`** 하나가 모든 컨텍스트를 안다. `cmd/mes-api`와 시험용 `internal/testkit/testapp`이 같은 조립을 호출 |
| 화면 | 도메인별 기능 분할 | `web/src/domains/<ctx>/`, 공개는 `index.ts`만 |

```mermaid
flowchart LR
    CMD["cmd/mes-api"] --> BOOT["internal/bootstrap"]
    TA["internal/testkit/testapp"] --> BOOT
    BOOT --> M["internal/&lt;ctx&gt; (module.go)"]
    M --> AD["adapter/pg · http · events"] --> APP["app"] --> DOM["domain"]
    APP -. "구현 제공" .-> C["contract"]
    OTHER["다른 컨텍스트 app·adapter"] -- "허용" --> C
    APP & AD --> PL["internal/platform"]
```

---

## 2. 폴더 지도

```
cmd/mes-api/            실행 파일 — bootstrap.Build() 호출 (서버 기동은 T-PL01)
cmd/linesim-replay/     LineSim 재생기 (T-LS01)
internal/
  bootstrap/            조립 지점: 14개 Module 생성·연결
  platform/             업무 규칙 없는 기술 커널: db clock ids problem outbox idempotency httpx sse fault
  testkit/              시험 도구(NewDB, FakeClock, Seed, AssertAudit, AssertBlocked) — 앱 조립을 모름
  testkit/testapp/      앱 전체 조립 시험 도구(NewApp, DispatchAll) — 외부 시험 패키지·tests/**에서만
  archtest/             경계 검사 R1~R8 + 자가 시험(testdata/)
  <ctx>/                14개 업무 컨텍스트 (아래 §4), 모두 같은 골격:
    README.md  doc.go  module.go
    contract/  ports.go types.go events.go
    domain/    errors.go (+ 애그리거트 파일)
    app/       ports.go commands.go queries.go (+ 유스케이스 파일)
    adapter/   pg/ http/ events/
db/migrations/          NNNN_<ctx>_<설명>.up/down.sql (T-PL01부터)
db/seed/<ctx>/          컨텍스트별 합성 데이터
tests/                  scenarios/ load/ recovery/ fixtures/linesim/
web/src/                app/(셸·라우터) shared/(공용 부품) domains/<ctx>/(화면 도메인)
scripts/                doctor.ps1 scaffold.ps1 new-usecase.ps1 (task.ps1은 T-PL01)
```

### 새 파일은 어디에?

| 만들려는 것 | 위치 |
|---|---|
| 도메인 규칙·애그리거트·불변식 | `internal/<ctx>/domain/<aggregate>.go` |
| 유스케이스(명령·조회) | `internal/<ctx>/app/<usecase>.go` — `pwsh scripts/new-usecase.ps1 -Context <ctx> -Name <Name> -Task T-XX00` |
| Repository 인터페이스 / 구현(SQL) | `app/ports.go` / `adapter/pg/<aggregate>_repo.go` (SQL은 자기 스키마만, R8) |
| 다른 컨텍스트에 주는 인터페이스·DTO | `internal/<ctx>/contract/ports.go`·`types.go` |
| 이벤트 이름·payload | 발행하는 컨텍스트의 `contract/events.go` |
| 다른 컨텍스트 이벤트 구독 핸들러 | 구독하는 컨텍스트의 `adapter/events/` (app 명령 호출, 멱등) |
| HTTP 핸들러·요청 DTO·에러 매핑 | `internal/<ctx>/adapter/http/` |
| 컨텍스트 간 연결(포트 주입) | `internal/bootstrap/bootstrap.go` |
| 공통 기술(트랜잭션, 시계, 에러 모델) | `internal/platform/<pkg>/` |
| 시나리오 E2E | `tests/scenarios/` (`TestSC<NN>_…`) |
| 화면 페이지 | `web/src/domains/<ctx>/pages/` + `routes.tsx` |
| 여러 도메인이 쓰는 화면 부품 | `web/src/shared/` (도메인 지식 없이) |

---

## 3. 의존 규칙 — `internal/archtest`가 강제

`go test -count=1 ./internal/archtest/...` (캐시 때문에 `-count=1` 필수). 운영 코드와 **시험 코드의 import 모두** 검사한다(R5만 시험 예외).

| # | 규칙 | 위반 메시지 예 |
|---|---|---|
| R1 | `domain`은 모듈 내부 패키지를 import하지 않는다(자기 domain 하위 제외) | `R1 batch/domain → platform/clock (domain은 모듈 내부 import 금지)` |
| R2 | 다른 컨텍스트는 그 `contract`만 import한다 | `R2 batch/app → recipe/app (다른 컨텍스트는 contract만)` |
| R3 | `contract`는 `platform`만 import한다 | `R3 batch/contract → batch/domain (contract는 platform만 import)` |
| R4 | `app`은 자기 `adapter`를 import하지 않는다 | `R4 batch/app → batch/adapter/pg (app은 adapter import 금지)` |
| R5 | 운영 코드는 `testkit`을 import하지 않는다 | `R5 batch/app → testkit (운영 코드에서 testkit 금지)` |
| R6 | `platform`은 업무 컨텍스트를 import하지 않는다(testkit은 업무 컨텍스트가 아님 — platform 시험 코드에서 사용 가능, 운영 코드는 R5) | `R6 platform/db → batch/contract (platform은 업무 컨텍스트 import 금지)` |
| R7 | 컨텍스트 루트(`module.go` 패키지)는 `cmd/**`·`internal/bootstrap`에서만, `bootstrap`은 `cmd/**`·`testkit/**`에서만 import한다 | `R7 recipe/adapter/http → batch (컨텍스트 루트는 cmd·internal/bootstrap에서만)` |
| R8 | `adapter/pg`의 SQL 문자열은 자기 스키마만, `platform`의 SQL은 `platform` 스키마만 참조한다 | `R8 batch/adapter/pg/repo.go:7 → deviation.deviation (SQL은 자기 스키마 batch만)` |

- **import 순환 주의**: 컨텍스트 내부 시험(`package app`)에서 `testkit/testapp`을 쓰면 `testapp → bootstrap → <ctx> → <ctx>/app` 순환이 생긴다. 앱 전체가 필요한 시험은 외부 시험 패키지(`package http_test`)나 `tests/**`에 둔다.
- 화면 경계(ESLint, `web/eslint.config.js`): `shared` → `domains`·`app` 금지, 다른 도메인은 `@/domains/<b>`(index.ts)만, 상대 경로로 도메인 폴더를 벗어나 다른 도메인에 들어가기 금지. 자가 시험 `web/eslint.boundaries.test.ts`.

---

## 4. 컨텍스트 목록 (14 + platform)

| 코드 | 패키지 | 책임 | 담당 작업 |
|---|---|---|---|
| PL | [platform](internal/platform/doc.go) | 트랜잭션·outbox·inbox·멱등성 키·시계·에러 모델 — 업무 규칙 없음 | T-PL01·02 |
| AU | [audit](internal/audit/README.md) | 추가만 가능한 감사 원장, 해시 체인, 무결성 검증 | T-AU01·02 |
| ID | [identity](internal/identity/README.md) | 사용자·역할·세션·재인증 | T-ID01 |
| SG | [signature](internal/signature/README.md) | 서명 의미 3종과 대상 해시 바인딩, 서명 검증 | T-SG01·02 |
| RC | [recipe](internal/recipe/README.md) | 마스터 레시피 작성·버전·승인·유효화 | T-RC01·02 |
| BT | [batch](internal/batch/README.md) | 배치 생성·작업지시 발행, 단계 착수·완료, 순서·게이트, 보류, 포장 LOT·포장재 기록 | T-BT01~04 |
| MT | [material](internal/material/README.md) | 원료·포장재 LOT의 상태·재시험일·사용기한·수량, 사용 가능 판정 | T-MT01 |
| DP | [dispensing](internal/dispensing/README.md) | 칭량 지시·칭량 기록·허용 오차 판정·원료 소비 | T-DP01 |
| EQ | [equipment](internal/equipment/README.md) | 설비·실·저울의 청소 상태·유효기간, 저울 점검, 사용 예약, 라인 클리어런스 | T-EQ01·02 |
| HT | [holdtime](internal/holdtime/README.md) | 중간 제품 보관 시간 시계, 경고·초과, QA 예외 승인 | T-HT01 |
| QC | [quality](internal/quality/README.md) | IPC 입력·규격 판정·연속 이탈 감지 | T-QC01 |
| DV | [deviation](internal/deviation/README.md) | 일탈 생성·조사·CAPA·종결, 보류 요청·해제 요청 | T-DV01·02 |
| GN | [genealogy](internal/genealogy/README.md) | LOT ↔ 배치 ↔ 중간 제품 ↔ 포장 LOT 그래프, 정·역추적 | T-GN01 |
| LS | [linesim](internal/linesim/README.md) | 외부 시뮬레이터 이벤트 수신·번역(ACL) | T-LS01 |
| RV | [review](internal/review/README.md) | 예외 기반 배치 기록 검토, 출하 승인·거부 결정 | T-RV01·02 |

---

## 5. 상세 문서

- 도메인: [04 컨텍스트 맵](docs/design/04-context-map.md) · [05 도메인 모델](docs/design/05-domain-model.md) · [06 상태 기계](docs/design/06-state-machines.md) · [07 에러 코드](docs/design/07-error-codes.md) · [08 ERD](docs/design/08-erd.md) · [09 시험 계획](docs/design/09-test-plan.md) · [03 용어집](docs/design/03-glossary.md)
- 결정: [docs/adr/](docs/adr/) ADR-001~009 · [10 설계 검토(동결 규칙)](docs/design/10-design-review.md)
- 작업 규칙: [C01 AI 협업 규칙](docs/tasks/01_공통/C01_AI협업규칙.md)
