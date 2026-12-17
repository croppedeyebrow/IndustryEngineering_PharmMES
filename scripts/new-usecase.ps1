# 목적: 유스케이스 하나를 추가할 때 같은 위치·같은 머리 주석으로 파일 세트를 만든다(구조 일관성).
# 기능: app/<snake>.go, app/<snake>_test.go, adapter/http/<snake>_handler.go, adapter/http/<snake>_handler_test.go 생성.
#       이미 있는 파일은 건너뛴다(멱등). 생성된 시험은 일부러 실패한다 — 시험을 먼저 채우라는 뜻(C01 시험 먼저).
# 도메인: PL 플랫폼  |  작업: S01  |  연관: docs/tasks/00_프로젝트초기설정_아키텍처폴더구조.md §7, ARCHITECTURE.md
# 사용: pwsh scripts/new-usecase.ps1 -Context batch -Name StartStep -Task T-BT02 [-Kind command|query]
param(
  [Parameter(Mandatory)][string]$Context,
  [Parameter(Mandatory)][ValidatePattern('^[A-Z][A-Za-z0-9]+$')][string]$Name,
  [Parameter(Mandatory)][ValidatePattern('^T-[A-Z]{2}\d{2}$')][string]$Task,
  [ValidateSet("command","query")][string]$Kind = "command",
  [string]$Root = (Resolve-Path "$PSScriptRoot\..")
)
$ErrorActionPreference = "Stop"

$codes = @{ audit="AU"; identity="ID"; signature="SG"; recipe="RC"; batch="BT"; material="MT"; dispensing="DP";
            equipment="EQ"; holdtime="HT"; quality="QC"; deviation="DV"; genealogy="GN"; linesim="LS"; review="RV" }
if (-not $codes.ContainsKey($Context)) { throw "알 수 없는 컨텍스트: $Context (허용: $($codes.Keys -join ', '))" }
if (-not (Test-Path (Join-Path $Root "internal/$Context/module.go"))) { throw "internal/$Context 골격이 없음 — scripts/scaffold.ps1 먼저" }
$code = $codes[$Context]

# StartStep → start_step, RecordIPCResult → record_ipc_result
$snake = ($Name -creplace '([a-z0-9])([A-Z])','$1_$2' -creplace '([A-Z]+)([A-Z][a-z])','$1_$2').ToLower()
$lower = $Name.Substring(0,1).ToLower() + $Name.Substring(1)
$kindKo = @{ command="명령(상태 변경 — 업무 변경·감사·outbox를 같은 트랜잭션에서)"; query="조회(상태 변경 없음)" }[$Kind]

function New-FileIfMissing($rel, $content) {
  $full = Join-Path $Root $rel
  New-Item -ItemType Directory -Force (Split-Path $full) | Out-Null
  if (-not (Test-Path $full)) {
    [IO.File]::WriteAllText($full, $content.Replace("`r`n","`n"), [Text.UTF8Encoding]::new($false))
    "created  $rel"
  } else { "skip     $rel" }
}

$app = "internal/$Context/app"
$http = "internal/$Context/adapter/http"

New-FileIfMissing "$app/$snake.go" @"
// 목적: $code $Name 유스케이스 — $kindKo.
// 기능: (작업 $Task 에서 구체화: 입력 검증 → 애그리거트 로드 → 불변식 → 저장 → 감사 → 이벤트)
// 도메인: $code  |  작업: $Task  |  연관: $app/${snake}_test.go, $http/${snake}_handler.go
package app

"@

New-FileIfMissing "$app/${snake}_test.go" @"
// 목적: $code $Name 유스케이스 시험.
// 기능: 요구사항을 증명하는 시험은 Test${code}_REQ<NNN>_<설명> 이름을 쓴다(docs/design/09-test-plan.md §6).
// 도메인: $code  |  작업: $Task  |  연관: $app/$snake.go
package app

import "testing"

func Test${code}_${Name}_WriteTestsFirst(t *testing.T) {
	t.Fatal("시험을 먼저 작성하고 이 자리표시 시험을 지운다 ($Task)")
}

"@

New-FileIfMissing "$http/${snake}_handler.go" @"
// 목적: $code $Name HTTP 핸들러 — 요청 DTO 해석, app 호출, problem+json 에러 매핑.
// 기능: (작업 $Task 에서 구체화) 도메인 타입을 JSON으로 직접 내보내지 않는다.
// 도메인: $code  |  작업: $Task  |  연관: $app/$snake.go, docs/design/07-error-codes.md
package http

// ${lower}Request는 $Name 요청 본문이다.
type ${lower}Request struct{}

"@

New-FileIfMissing "$http/${snake}_handler_test.go" @"
// 목적: $code $Name API 시험 — HTTP 상태·problem 코드·blockReasons·멱등성·역할.
// 기능: 차단 코드마다 시험 최소 1개(docs/design/09-test-plan.md §4).
// 도메인: $code  |  작업: $Task  |  연관: $http/${snake}_handler.go
package http

import "testing"

func Test${code}_${Name}Handler_WriteTestsFirst(t *testing.T) {
	t.Fatal("API 시험을 먼저 작성하고 이 자리표시 시험을 지운다 ($Task)")
}

"@
