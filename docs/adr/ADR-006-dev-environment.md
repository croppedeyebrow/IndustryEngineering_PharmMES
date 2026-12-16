# ADR-006: 개발 환경 — Windows 네이티브 + Docker Desktop, CI ubuntu, 작업 실행은 PowerShell 스크립트

상태: 채택
날짜: 2026-12-16
연관: S00(`scripts/doctor.ps1`), `.gitattributes`, T-PL01, C01·C03

## 맥락
- 개발자 PC는 Windows 11, 도구는 S00에서 설치·확인(아래 점검 결과). CI는 GitHub Actions ubuntu.
- 로컬과 CI가 같은 명령으로 돌아야 한다 — 백업 복원·시험 보고서 재현(NFR-REL-001, T-OP02).
- 줄바꿈·경로 차이로 생기는 문제를 막아야 한다.
- `make`가 설치되지 않았다(S00 winget 설치 실패, 아래 점검 결과).

## 선택지
| 선택지 | 장점 | 단점 |
|---|---|---|
| A. Windows 네이티브 + Docker Desktop(PostgreSQL), CI ubuntu | 현재 환경 그대로, 점검 통과. 줄바꿈은 `.gitattributes`(LF 정규화)로 해결 | 로컬(Windows)과 CI(Linux) 차이 존재 |
| B. WSL2 안에서 개발 | CI와 같은 Linux | 파일 시스템 경계(성능·편집기), 기존 습관과 다름 |

작업 실행 도구:
| 하위 선택지 | 장점 | 단점 |
|---|---|---|
| A. PowerShell 스크립트 `scripts/task.ps1 <대상>` | pwsh 7이 Windows와 ubuntu CI 모두에 있음, 기존 `doctor.ps1`과 같은 방식, 추가 설치 없음 | 문서의 `make X` 표기를 바꿔야 함 |
| B. make 설치(scoop 등) | 관례적 | 설치 실패 이력, Windows에서 쉘 차이(경로·인용) 처리 필요 |
| C. Go 기반 실행기(mage 등) | 언어 통일 | 도구 추가, 단순 명령에 과함 |

## 결정
**Windows 네이티브 + Docker Desktop으로 개발하고 CI는 GitHub Actions ubuntu로 하며, 작업 실행은 make 대신 `pwsh scripts/task.ps1 <대상>`(대상: `up down migrate migrate-down seed check test e2e demo web-dev`)으로 통일한다.**

## 결과
- 좋아지는 것: 로컬과 CI가 같은 스크립트, 추가 설치 없음.
- 감수하는 것: 문서의 `make X`를 `pwsh scripts/task.ps1 X`로 바꿈(D06에서 일괄 반영). PowerShell 문법을 CI 작성자도 알아야 함.
- 다시 볼 조건: 협업자가 늘고 Linux/macOS 개발자가 많아지면 make 래퍼 추가 검토.

## 점검 결과 (S00 `scripts/doctor.ps1`, 2026-12-13)
```
pwsh            OK   7.7.1
git             OK   git version 2.43.0.windows.1
gh              OK   gh version 2.106.1 (2026-12-04)
go              OK   go version go1.27.4 windows/amd64
node            OK   v22.23.4
npm             OK   10.9.9
docker          OK   28.3.2
make            FAIL (설치 실패 — 이 ADR로 make 불필요, doctor 점검 항목에서 제외)
golangci-lint   OK   2.15.0
migrate         OK   dev
git autocrlf     = false
git defaultBranch= master
```
