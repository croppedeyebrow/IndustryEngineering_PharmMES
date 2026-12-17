# 목적: make 대신 쓰는 작업 실행기(ADR-006). 로컬(Windows)과 CI(ubuntu)가 같은 스크립트를 쓴다.
# 기능: 대상 up down migrate migrate-down seed check test e2e demo web-dev.
#       .env가 있으면 읽고(이미 설정된 환경 변수가 우선), 외부 도구는 고정 버전 `go run`으로 실행해 설치 없이 같은 버전을 쓴다.
#       psql은 양쪽 모두 `docker compose exec`로 컨테이너 안의 것을 쓴다(Windows에 psql 없음 — T-PL01 결정 2).
# 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: docker-compose.yml, db/roles.sql, db/migrations, .golangci.yml, .github/workflows/ci.yml
# 사용: pwsh scripts/task.ps1 <대상> [-All] [-Volumes]
param(
  [Parameter(Position = 0)]
  [ValidateSet("up", "down", "migrate", "migrate-down", "seed", "check", "test", "e2e", "demo", "web-dev", "help")]
  [string]$Target = "help",
  [switch]$All,      # migrate-down: 전부 되돌리기(기본은 1단계)
  [switch]$Volumes   # down: DB 볼륨까지 삭제
)
$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $true   # 외부 명령 실패(종료 코드 ≠ 0)를 오류로
$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
Set-Location $Root

# 도구 버전 고정 (올릴 때는 여기만)
$MigrateVersion = "v4.20.1"
$GolangciVersion = "v2.16.0"

function Write-Step($msg) { Write-Host "==> $msg" -ForegroundColor Cyan }

function Import-DotEnv {
  $path = Join-Path $Root ".env"
  if (-not (Test-Path $path)) { return }
  foreach ($line in Get-Content $path) {
    $t = $line.Trim()
    if ($t -eq "" -or $t.StartsWith("#") -or -not $t.Contains("=")) { continue }
    $k, $v = $t.Split("=", 2)
    $k = $k.Trim()
    if (-not [Environment]::GetEnvironmentVariable($k)) {
      [Environment]::SetEnvironmentVariable($k, $v.Trim().Trim('"', "'"))
    }
  }
}

function Get-RequiredEnv($name) {
  $v = [Environment]::GetEnvironmentVariable($name)
  if (-not $v) { throw "$name 이 없음 — .env.example을 .env로 복사하거나 CI env에 설정" }
  return $v
}

function Get-UrlPassword($url) {
  $info = ([Uri]$url).UserInfo
  if (-not $info.Contains(":")) { throw "접속 문자열에 비밀번호가 없음: $url" }
  return [Uri]::UnescapeDataString($info.Split(":", 2)[1])
}

function Invoke-Migrate([string[]]$migrateArgs) {
  $url = (Get-RequiredEnv "MES_MIGRATOR_URL") -replace '^postgres(ql)?://', 'pgx5://'
  go run -tags pgx5 "github.com/golang-migrate/migrate/v4/cmd/migrate@$MigrateVersion" -path db/migrations -database $url @migrateArgs
}

function Invoke-Web([string[]]$npmArgs) {
  Push-Location (Join-Path $Root "web")
  try {
    if (-not (Test-Path "node_modules")) { Write-Step "web: npm ci"; npm ci --no-fund --no-audit }
    npm @npmArgs
  } finally { Pop-Location }
}

Import-DotEnv

switch ($Target) {
  "up" {
    Write-Step "PostgreSQL 16 기동 (docker compose up --wait)"
    docker compose up -d --wait
    Write-Step "역할 준비 (db/roles.sql, 관리자 계정)"
    $migratorPw = Get-UrlPassword (Get-RequiredEnv "MES_MIGRATOR_URL")
    $appPw = Get-UrlPassword (Get-RequiredEnv "MES_DB_URL")
    Get-Content (Join-Path $Root "db/roles.sql") -Raw |
      docker compose exec -T db psql -q -U postgres -d pharmmes -v "migrator_password=$migratorPw" -v "app_password=$appPw" -f -
    Write-Step "완료 — 다음: pwsh scripts/task.ps1 migrate"
  }
  "down" {
    if ($Volumes) { Write-Step "DB 중지 + 볼륨 삭제"; docker compose down -v }
    else { Write-Step "DB 중지 (볼륨 유지)"; docker compose down }
  }
  "migrate" {
    Write-Step "마이그레이션 up (mes_migrator)"
    Invoke-Migrate @("up")
  }
  "migrate-down" {
    if ($All) { Write-Step "마이그레이션 전부 down"; Invoke-Migrate @("down", "-all") }
    else { Write-Step "마이그레이션 1단계 down"; Invoke-Migrate @("down", "1") }
  }
  "seed" {
    Write-Step "시드 (앱 명령으로 등록 — D05 결정 2)"
    go run ./cmd/mes-api seed
  }
  "check" {
    Write-Step "gofmt"
    $unformatted = gofmt -l .
    if ($unformatted) { $unformatted; throw "gofmt 필요: gofmt -w ." }
    Write-Step "golangci-lint $GolangciVersion"
    go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$GolangciVersion" run ./...
    Write-Step "go test -short (archtest 포함, DB 시험은 건너뜀)"
    go test -short -count=1 ./...
    Write-Step "web: lint · 타입 검사 · 시험"
    Invoke-Web @("run", "lint")
    Invoke-Web @("exec", "--", "tsc", "-b")
    Invoke-Web @("test")
    Write-Step "check 통과"
  }
  "test" {
    Write-Step "go test (DB 포함 전체)"
    go test -count=1 ./...
  }
  "e2e" {
    Write-Step "시나리오·복구·부하 (tests/**) — 시나리오는 각 기능 작업에서 추가"
    $pkgs = @(Get-ChildItem (Join-Path $Root "tests") -Recurse -Filter *.go -ErrorAction SilentlyContinue)
    if ($pkgs.Count -eq 0) { Write-Host "tests/** 에 아직 시험이 없음 — 건너뜀"; break }
    go test -count=1 ./tests/...
  }
  "demo" {
    Write-Host "demo: T-OP03(데모·README)에서 구현한다."
  }
  "web-dev" {
    Write-Step "화면 개발 서버 (API는 :8080으로 프록시)"
    Invoke-Web @("run", "dev")
  }
  "help" {
    @"
사용: pwsh scripts/task.ps1 <대상>
  up            PostgreSQL 기동 + 역할 준비
  down          DB 중지 (-Volumes: 데이터까지 삭제)
  migrate       마이그레이션 적용
  migrate-down  1단계 되돌리기 (-All: 전부)
  seed          시드 데이터 (mes-api seed)
  check         gofmt · golangci-lint · go test -short · web lint/tsc/test
  test          go test 전체(DB 포함)
  e2e           tests/** 시나리오·복구·부하
  demo          (T-OP03)
  web-dev       화면 개발 서버
"@
  }
}
