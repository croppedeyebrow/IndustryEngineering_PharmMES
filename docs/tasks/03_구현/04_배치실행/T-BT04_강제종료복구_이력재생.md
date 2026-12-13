# T-BT04 — 강제 종료 복구 · 배치 이력 재생 일치 검증

| 항목 | 내용 |
|---|---|
| 도메인 | BT 배치실행 (핵심) + PL outbox |
| 주차 | W7 (3~4일차) |
| 브랜치 | `test/T-BT04-crash-recovery` |
| 선행 | T-BT03, T-DV01 (보류 이벤트까지 포함해 재생) |
| 요구사항 | REQ-BT-008, ADR-007 |
| 관련 시나리오 | 보조 검증 "복구" |

## 1. 목표
단계 처리 중 프로세스를 강제로 죽이고 재시작해도 ① 반쯤 쓰인 데이터가 없고 ② `batch_event` 재생으로 만든 상태 = 테이블 상태 ③ outbox 이벤트가 유실·중복 없이 전달됨을 증명한다.

## 2. 도메인 규칙
- INV-BT-15: `Replay(events) → BatchState`는 순수 함수. 모든 Batch 상태 변경 메서드는 대응 이벤트를 남기고, 재생은 같은 전이를 적용.
- INV-BT-16: 시작 시 정합성 점검(startup check): 모든 진행 중 배치에 대해 `Replay == Load`; 불일치 시 `/readyz` 실패 + 불일치 보고(자동 수정하지 않음 — 사람이 판단).
- INV-BT-17: outbox 미발행 이벤트는 재시작 후 디스패처가 전달, 구독자 inbox_dedup으로 중복 무해.

## 3. 시스템 설계 — 실패 주입 지점
| 지점 | 방법 | 기대 |
|---|---|---|
| F1: 업무 tx 커밋 직전 | 환경변수 `MES_FAULT=before_commit:StartStep` → `os.Exit(137)` | 아무것도 안 바뀜, 재요청(같은 키) 성공 1회 |
| F2: 커밋 직후, 응답 전 | `after_commit:StartStep` | 상태 변경됨, 재요청 시 멱등 응답 재생 |
| F3: outbox 디스패치 중(구독자 처리 후, published 기록 전) | `dispatcher_after_handle` | 재시작 후 재전달, 구독 결과 1회 |
- 실패 주입은 빌드 태그 `faultinject`로만 컴파일(운영 바이너리에 없음)
- 시험 하네스: 자식 프로세스로 `mes-api` 실행 → 요청 → 자식 종료 확인 → 재시작 → 검증

## 4. DB
변경 없음 (`batch.batch_event`는 T-BT01부터 기록 중). 필요 시 재생 검증용 뷰.

## 5. 백엔드 / 시험
| 파일 | 역할 |
|---|---|
| `internal/batch/domain/replay.go` | 이벤트 → 상태 |
| `internal/batch/app/consistency_check.go` | 시작 시 점검 |
| `internal/platform/fault/fault.go` | 빌드 태그 기반 주입 |
| `tests/recovery/crash_test.go` | 하네스 + F1~F3 |
| `tests/recovery/replay_property_test.go` | 무작위 명령 시퀀스 1,000개 → Replay == Load (속성 기반 시험) |

## 6. API
변경 없음. `/readyz`가 정합성 점검 결과 포함.

## 7. 화면
- `/admin/system`: 시작 시 정합성 점검 결과, outbox 대기·dead 건수 (운영 가시성)

## 8. 시험 · 통과 기준
| 시험 | 기준 |
|---|---|
| `TestBT_REQ008_CrashBeforeCommit_NoPartialState` | 단계·감사·outbox·event 모두 변경 0 |
| `TestBT_REQ008_CrashAfterCommit_IdempotentRetry` | 재요청 응답 = 처음 결과, 부수효과 1 |
| `TestPL_CrashDuringDispatch_RedeliveredOnce` | 구독 결과(예: HT 시계 생성) 1건 |
| `TestBT_ReplayEqualsLoad_Property` | 1,000 시퀀스 전부 일치 |

## 9. 완료 조건
- [ ] 위 4개 통과 (CI에서는 F1~F3 각 10회, 수동으로 100회)
- [ ] `docs/test-report/recovery.md`에 방법·결과
- [ ] 운영 빌드에 fault 코드 없음 확인(`go build` 후 심볼 검사)

## 10. 하지 않는 것
DB 서버 장애·복제, 전면 이벤트 소싱.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-BT04 강제 종료 복구.
실패 주입은 빌드 태그로만 컴파일되게 하고, 자식 프로세스를 실제로 죽였다 살리는 하네스를 만들어라.
Replay 순수 함수에 대해 무작위 명령 시퀀스 속성 시험을 작성하고, 불일치가 나면 최소 재현 시퀀스를 출력하게 해라.
```
