# 목적: S01 폴더 구조와 빈 패키지 골격을 한 번에 만든다.
# 기능: 컨텍스트 표를 읽어 internal/<ctx>/{contract,domain,app,adapter/*}와 머리 주석 달린 doc.go·module.go·README.md를 생성.
#       이미 있는 파일은 건너뛴다(멱등). 화면 domains 폴더, db·tests 자리도 만든다.
# 도메인: PL 플랫폼  |  작업: S01  |  연관: docs/tasks/00_프로젝트초기설정_아키텍처폴더구조.md §6, ARCHITECTURE.md, docs/design/04-context-map.md §1
# 사용: pwsh scripts/scaffold.ps1   (출력: created/skip 목록, 마지막 줄에 합계)
param([string]$Root = (Resolve-Path "$PSScriptRoot\.."))
$ErrorActionPreference = "Stop"

# code, package, 한글 이름, 책임(04 §1), 애그리거트(04 §1), 화면 여부, 작업 문서 폴더
$contexts = @(
  @("AU","audit","감사","추가만 가능한 감사 원장, 해시 체인, 무결성 검증","AuditEntry",$true,"01_감사"),
  @("ID","identity","식별인증","사용자·역할·세션·재인증","User, Session",$true,"02_식별인증"),
  @("SG","signature","전자서명","서명 의미 3종과 대상 해시 바인딩, 서명 검증","Signature",$false,"11_전자서명"),
  @("RC","recipe","레시피","마스터 레시피 작성·버전·승인·유효화","MasterRecipe(+RecipeVersion)",$true,"03_레시피"),
  @("BT","batch","배치실행","배치 생성·작업지시 발행, 단계 착수·완료, 순서·게이트, 보류, 포장 LOT·포장재 기록","Batch(+Step, BatchHold)",$true,"04_배치실행"),
  @("MT","material","원료","원료·포장재 LOT의 상태·재시험일·사용기한·수량, 사용 가능 판정","MaterialLot",$true,"05_원료"),
  @("DP","dispensing","칭량","칭량 지시·칭량 기록·허용 오차 판정·원료 소비","DispenseOrder(+DispenseRecord)",$true,"06_칭량"),
  @("EQ","equipment","설비청소","설비·실·저울의 청소 상태·유효기간, 저울 점검, 사용 예약, 라인 클리어런스","Equipment, Room, LineClearance",$true,"07_설비청소"),
  @("HT","holdtime","보관시간","중간 제품 보관 시간 시계, 경고·초과, QA 예외 승인","HoldClock",$true,"08_보관시간"),
  @("QC","quality","품질IPC","IPC 입력·규격 판정·연속 이탈 감지","IpcSeries(+IpcResult)",$true,"09_품질IPC"),
  @("DV","deviation","일탈","일탈 생성·조사·CAPA·종결, 보류 요청·해제 요청","Deviation",$true,"10_일탈"),
  @("GN","genealogy","계보","LOT ↔ 배치 ↔ 중간 제품 ↔ 포장 LOT 그래프, 정·역추적","GenealogyLink(추가 전용 간선)",$true,"12_계보"),
  @("LS","linesim","LineSim연동","외부 시뮬레이터 이벤트 수신·번역(ACL)","없음(수신 로그만)",$true,"13_LineSim연동"),
  @("RV","review","검토출하","예외 기반 배치 기록 검토, 출하 승인·거부 결정","BatchReview",$true,"14_검토출하")
)
$platformPkgs = [ordered]@{
  "db"="pgx 풀, WithTx 트랜잭션 헬퍼 (T-PL01)"; "clock"="Clock 인터페이스·서버 UTC 시각 (T-PL02)"; "ids"="UUIDv7 발급 (T-PL02)";
  "problem"="problem+json 에러 모델·blockReasons (T-PL02)"; "outbox"="outbox 기록·폴링 디스패처·inbox 중복 제거 (T-PL02)";
  "idempotency"="Idempotency-Key 미들웨어 (T-PL02)"; "httpx"="라우터·공통 미들웨어 (T-PL01)";
  "sse"="SSE 허브 (T-HT01)"; "fault"="빌드 태그 faultinject 실패 주입 (T-PL02 골격·F3 → T-BT04)"
}

$script:created = 0; $script:skipped = 0
function New-FileIfMissing($path, $content) {
  $full = Join-Path $Root $path
  New-Item -ItemType Directory -Force (Split-Path $full) | Out-Null
  if (-not (Test-Path $full)) {
    [IO.File]::WriteAllText($full, $content.Replace("`r`n","`n"), [Text.UTF8Encoding]::new($false))
    "created  $path"; $script:created++
  } else { "skip     $path"; $script:skipped++ }
}
function Get-GoDoc($pkg, $purpose, $ctxLabel, $related) {
@"
// 목적: $purpose
// 기능: (이 패키지를 채우는 작업에서 구체화)
// 도메인: $ctxLabel  |  작업: S01(골격)  |  연관: $related
package $pkg

"@
}
function Get-GoFile($pkg, $purpose, $feature, $ctxLabel, $related) {
@"
// 목적: $purpose
// 기능: $feature
// 도메인: $ctxLabel  |  작업: S01(골격)  |  연관: $related
package $pkg

"@
}

# --- platform · testkit ---
New-FileIfMissing "internal/platform/doc.go" (Get-GoDoc "platform" "업무 규칙 없는 공유 기술 커널. 모든 컨텍스트가 import 가능(R6: platform은 업무 컨텍스트를 import하지 않음)." "PL 플랫폼" "docs/tasks/01_공통/C03_아키텍처_코드구조.md")
foreach ($k in $platformPkgs.Keys) {
  New-FileIfMissing "internal/platform/$k/doc.go" (Get-GoDoc $k $platformPkgs[$k] "PL 플랫폼" "docs/tasks/01_공통/C03_아키텍처_코드구조.md")
}
New-FileIfMissing "internal/testkit/doc.go" (Get-GoDoc "testkit" "시험 전용 도구(NewDB, FakeClock, Seed, AssertAudit, AssertBlocked). 운영 코드 import 금지(R5). 앱 조립을 모른다 — 컨텍스트 내부 시험이 import해도 순환이 생기지 않게." "PL 플랫폼" "docs/design/09-test-plan.md §5")
New-FileIfMissing "internal/testkit/testapp/doc.go" (Get-GoDoc "testapp" "앱 전체를 httptest 서버로 조립(NewApp, DispatchAll). internal/bootstrap을 호출한다. 외부 시험 패키지(*_test)·tests/**에서만 쓴다(내부 시험에서 쓰면 import 순환)." "PL 플랫폼" "internal/bootstrap, docs/design/09-test-plan.md §5 (T-PL02)")

# --- 업무 컨텍스트 ---
foreach ($c in $contexts) {
  $code,$p,$name,$resp,$agg,$ui,$taskDir = $c
  $label = "$code $name"
  $base = "internal/$p"
  New-FileIfMissing "$base/doc.go" (Get-GoDoc $p $resp $label "$base/README.md, docs/design/04-context-map.md §1")
  New-FileIfMissing "$base/module.go" @"
// 목적: $label 컨텍스트 조립 지점. internal/bootstrap만 호출한다(R7).
// 기능: 의존성을 받아 app 서비스·어댑터를 만들고 라우트·구독을 등록한다. (필드는 T-PL01/T-PL02 이후 추가)
// 도메인: $label  |  작업: S01(골격)  |  연관: internal/bootstrap, $base/app, $base/adapter
package $p

// Deps는 이 컨텍스트가 바깥에서 받는 의존성이다. 다른 컨텍스트 의존성은 contract 인터페이스로만 받는다.
type Deps struct{}

// Module은 조립된 컨텍스트다.
type Module struct{ deps Deps }

// New는 컨텍스트를 조립한다.
func New(d Deps) *Module { return &Module{deps: d} }

"@
  New-FileIfMissing "$base/contract/doc.go" (Get-GoDoc "contract" "$label 의 외부 공개면: 제공 포트·공개 DTO·이벤트 payload. 다른 컨텍스트가 import 가능한 유일한 패키지(R2), platform 외 import 금지(R3)." $label "docs/tasks/00_프로젝트초기설정_아키텍처폴더구조.md §1-1")
  New-FileIfMissing "$base/contract/ports.go" (Get-GoFile "contract" "$label 이 다른 컨텍스트에 제공하는 조회·서비스 인터페이스." "구현은 $base/app 또는 adapter/contractimpl. 목록은 04-context-map §5." $label "docs/design/04-context-map.md §5")
  New-FileIfMissing "$base/contract/types.go" (Get-GoFile "contract" "$label 공개 DTO(제공 포트의 입력·출력 타입)." "내부 domain 타입을 그대로 노출하지 않고 변환해서 담는다." $label "$base/contract/ports.go")
  New-FileIfMissing "$base/contract/events.go" (Get-GoFile "contract" "$label 이 발행하는 이벤트 이름 상수와 payload 타입." "구독자가 같은 타입으로 decode한다. 이름은 '<패키지>.<과거형>'." $label "docs/design/04-context-map.md §4 이벤트 카탈로그")
  New-FileIfMissing "$base/domain/doc.go" (Get-GoDoc "domain" "$label 애그리거트($agg)·값 객체·불변식. 순수 Go, 모듈 내부 import 금지(R1)." $label "docs/design/05-domain-model.md, docs/design/06-state-machines.md")
  New-FileIfMissing "$base/domain/errors.go" (Get-GoFile "domain" "$label 도메인 에러 코드 정의." "코드 형식은 ${code}_<REASON>. HTTP 매핑은 adapter/http에서." $label "docs/design/07-error-codes.md")
  New-FileIfMissing "$base/app/doc.go" (Get-GoDoc "app" "$label 유스케이스(명령·조회), 트랜잭션 경계, 필요 포트. 자기 adapter import 금지(R4)." $label "$base/domain, $base/contract")
  New-FileIfMissing "$base/app/ports.go" (Get-GoFile "app" "$label 이 바깥에 요구하는 포트(Repository, 다른 컨텍스트 조회 등)." "구현은 adapter/pg 또는 bootstrap 조립 시 다른 컨텍스트 contract 구현체가 주입된다." $label "$base/adapter/pg")
  New-FileIfMissing "$base/app/commands.go" (Get-GoFile "app" "$label 명령 서비스(상태 변경)." "업무 변경 + 감사 + outbox를 같은 트랜잭션에서. 유스케이스가 커지면 파일 하나씩(scripts/new-usecase.ps1)." $label "$base/app/ports.go")
  New-FileIfMissing "$base/app/queries.go" (Get-GoFile "app" "$label 조회 서비스." "상태를 바꾸지 않는다." $label "$base/app/ports.go")
  foreach ($a in "pg","http","events") {
    $desc = @{pg="Repository 구현, SQL 직접 작성(ORM 금지). SQL은 '$p.' 스키마만 참조(R8)"; http="HTTP 핸들러·DTO·라우트·에러 매핑"; events="다른 컨텍스트 이벤트 구독 → app 명령 호출(멱등)"}[$a]
    New-FileIfMissing "$base/adapter/$a/doc.go" (Get-GoDoc $a "$label $desc" $label "$base/app")
  }
  New-FileIfMissing "$base/README.md" @"
# $label (``internal/$p``)

> 목적: $label 컨텍스트 안내 — 책임·애그리거트·관련 문서 위치. 작업: S01(골격), 내용은 각 T-$code* 작업에서 보강.

**책임:** $resp

| 항목 | 내용 |
|---|---|
| 애그리거트 | $agg |
| 제공 포트 (``contract/ports.go``) | ``docs/design/04-context-map.md`` §5 |
| 필요 포트 (``app/ports.go``) | ``docs/design/05-domain-model.md`` §2 |
| 발행·구독 이벤트 | ``docs/design/04-context-map.md`` §4 |
| 불변식·상태 | ``docs/design/05-domain-model.md`` §2, ``docs/design/06-state-machines.md`` |
| DB 스키마 | ``$p`` (``docs/design/08-erd.md``) |
| 담당 작업 | ``docs/tasks/03_구현/$taskDir/`` |

"@
  if ($ui) {
    New-FileIfMissing "web/src/domains/$p/index.ts" @"
// 목적: $label 화면 도메인의 공개면. 다른 도메인·app은 이 파일만 import한다.
// 기능: routes와 외부에 주는 컴포넌트만 export.
// 도메인: $label  |  작업: S01(골격)  |  연관: web/src/app/router.tsx
export { routes } from './routes';

"@
    New-FileIfMissing "web/src/domains/$p/routes.tsx" @"
// 목적: $label 화면 경로 정의.
// 기능: 페이지는 해당 작업(T-$code*)에서 추가한다.
// 도메인: $label  |  작업: S01(골격)  |  연관: web/src/app/router.tsx
import type { RouteObject } from 'react-router';

export const routes: RouteObject[] = [];

"@
    foreach ($d in "pages","components","hooks") { New-FileIfMissing "web/src/domains/$p/$d/.gitkeep" "" }
  }
  New-FileIfMissing "db/seed/$p/.gitkeep" ""
}

# --- 기타 자리 ---
foreach ($d in "db/migrations","tests/scenarios","tests/load","tests/recovery","tests/fixtures/linesim") {
  New-FileIfMissing "$d/.gitkeep" ""
}
foreach ($d in "shared/api","shared/ui","shared/signature","shared/audit","shared/test/msw","app/areas") {
  New-FileIfMissing "web/src/$d/.gitkeep" ""
}
"합계: created $script:created, skip $script:skipped"
"다음: go build ./... ; go test -count=1 ./internal/archtest/..."
