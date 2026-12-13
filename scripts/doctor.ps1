# 목적: 개발 PC에 필요한 도구가 모두 설치·동작하는지 확인하고 버전을 출력한다.
# 기능: 각 명령의 버전을 찍고, 하나라도 없으면 종료 코드 1. 출력은 ADR-006에 붙인다.
# 작업: S00  |  연관: docs/tasks/00_초기세팅_명령문서.md, docs/adr/ADR-006
$checks = [ordered]@{
  "pwsh"           = { $PSVersionTable.PSVersion.ToString() }
  "git"            = { git --version }
  "gh"             = { (gh --version)[0] }
  "go"             = { go version }
  "node"           = { node --version }
  "npm"            = { npm --version }
  "docker"         = { docker version --format '{{.Server.Version}}' }
  "make"           = { (make --version)[0] }
  "golangci-lint"  = { golangci-lint --version }
  "migrate"        = { migrate -version 2>&1 }
}
$fail = $false
foreach ($k in $checks.Keys) {
  try { $v = & $checks[$k]; if (-not $v) { throw "empty" }; "{0,-15} OK   {1}" -f $k, ($v -join ' ') }
  catch { "{0,-15} FAIL {1}" -f $k, $_.Exception.Message; $fail = $true }
}
"git autocrlf     = $(git config --global core.autocrlf)"
"git defaultBranch= $(git config --global init.defaultBranch)"
if ($fail) { exit 1 }
