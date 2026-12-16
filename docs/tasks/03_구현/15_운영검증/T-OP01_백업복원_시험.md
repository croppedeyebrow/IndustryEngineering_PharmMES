# T-OP01 — 백업 · 복원 시험

| 항목 | 내용 |
|---|---|
| 도메인 | OP 운영검증 (전 컨텍스트) |
| 주차 | W10 (1일차) |
| 브랜치 | `test/T-OP01-backup-restore` |
| 선행 | T-AU02, T-RV02 |
| 요구사항 | NFR-REL-001, REQ-AU-003, NFR-REL-002 |
| 관련 시나리오 | 보조 "백업 복원" |

## 1. 목표
운영 DB를 백업하고 빈 서버에 복원했을 때 데이터 수·감사 해시 체인·서명 검증·배치 재생 정합성이 모두 일치함을 스크립트 한 번으로 증명한다.

## 2. 규칙
- 백업: `pg_dump -Fc` (논리 백업) — 백업 파일의 SHA-256을 함께 기록
- 복원 대상: 새 컨테이너(다른 포트)
- 검증 항목:
  1. 스키마별 테이블 행 수 일치
  2. 감사 체인 검증 통과 + 마지막 hash = 원본 마지막 hash = 최신 외부 체크포인트와 연속
  3. 전체 서명 VerifyAll 실패 0
  4. 모든 배치 Replay == Load
  5. 복원 서버로 앱을 띄우고 `/readyz` 정상, 시나리오 ① 재실행 통과
- 복원 소요 시간(RTO 참고값) 기록

## 3. 산출물
| 파일 | 역할 |
|---|---|
| `scripts/backup.sh`, `scripts/backup.ps1` | Windows·ubuntu 모두 |
| `scripts/restore_verify.sh` / `.ps1` | 복원 + 검증 1~5 |
| `cmd/integrity-report/main.go` | 행 수·체인·서명·재생 결과 JSON |
| `docs/runbook/backup-restore.md` | 절차·주의점 |
| `docs/test-report/backup-restore.md` | 결과 |

## 4. 화면
- `/admin/system`에 마지막 백업 시각·파일 해시 표시(수동 입력 또는 스크립트가 API로 보고)

## 5. 시험
- CI 워크플로(수동 트리거): 시드 + 시나리오 실행 → 백업 → 복원 → 검증
- 음성 시험: 백업 파일 1바이트 변조 → 복원 실패 또는 검증 실패를 확인
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestOP_NFRREL001_RestoreVerifiesChainAndCounts`(+ `backup-restore.md`), 검사 기록 `docs/test-report/inspection-no-delete.md`(NFR-REL-002)

## 6. 완료 조건
- [ ] 검증 1~5 모두 통과, 결과 보고서
- [ ] Windows(PowerShell)·ubuntu 양쪽 스크립트 동작
- [ ] 런북을 보고 다른 사람이 따라 할 수 있는 수준

## 7. 하지 않는 것
PITR(WAL 아카이빙), 자동 백업 스케줄.

## 8. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-OP01 백업 복원.
복원 후 검증(행 수, 해시 체인, 서명, 배치 재생, 시나리오 ① 재실행)을 한 명령으로 수행하는 스크립트를 Windows PowerShell과 bash 두 버전으로 만들어라.
백업 파일 변조 음성 시험을 포함해라.
```
