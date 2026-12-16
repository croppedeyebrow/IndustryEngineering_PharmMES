# T-LS01 — LineSim MVP-0 이벤트 재생 · 부패 방지 계층(ACL)

| 항목 | 내용 |
|---|---|
| 도메인 | LS LineSim연동 (지원, ACL) |
| 주차 | W8 (4~5일차) |
| 브랜치 | `feat/T-LS01-linesim-replay` |
| 선행 | T-BT02, T-QC01 (가능하면 T-SG02 이후) |
| 요구사항 | REQ-LS-001, REQ-LS-002 |
| 관련 시나리오 | ③을 수동 입력 대신 재생으로 시연 (데모 품질) |

## 1. 목표
LineSim 간이판(MVP-0)이 만든 **설비 이벤트 파일(JSONL)**을 재생기가 시간 순서대로 보내면, LS 어댑터가 이를 도메인 명령(단계 착수·완료 기록, 공정 파라미터, IPC 결과)으로 번역해 실행한다. 외부 형식은 도메인 안으로 들어오지 않는다.

## 2. 도메인 규칙
- INV-LS-1: 외부 이벤트 ID로 중복 수신 무시(`linesim.received_event` PK).
- INV-LS-2: 번역 실패·도메인 차단은 수신 로그에 결과 기록(`REJECTED: BT_SEQUENCE_VIOLATION`) — 재생기는 멈추지 않고 계속(설정으로 중단 가능).
- INV-LS-3: 자동 입력 기록의 행위자 = 시스템 사용자 `linesim` + 출처 표시(`source=LINESIM`) → 검토 화면에서 구분. 서명이 필요한 명령(완료 서명 등)은 자동 수행하지 않음 — 사람에게 남김.
- INV-LS-4: 재생 시각: 이벤트의 상대 시간 오프셋을 `--speed` 배속으로. 시스템 시각은 서버 Clock(시뮬레이터 시각을 저장 기준으로 쓰지 않음 — 원래 시각은 payload에 보존).

## 3. 시스템 설계
- 외부 이벤트 형식 (MVP-0, LineSim 쪽과 합의):
  ```json
  {"event_id":"...","t_offset_s":120,"line":"TAB-01","type":"TABLET_WEIGHT_SAMPLE",
   "batch_no":"PRD-A-26-0001","data":{"weights_mg":[501.2,498.7,...]}}
  ```
  유형: `EQUIPMENT_RUN_STARTED/STOPPED`, `PROCESS_VALUE`(온도·시간·LOD), `TABLET_WEIGHT_SAMPLE`, `HARDNESS_SAMPLE`
- 번역 표(`internal/linesim/app/translator.go`): 외부 유형 → BT/QC 앱 명령 (포트 경유)
- 재생기 `cmd/linesim-replay --file scenario3.jsonl --speed 60 --api http://localhost:8080` → `POST /api/v1/linesim/events`
- 시나리오 파일: `tests/fixtures/linesim/normal_run.jsonl`, `ipc_excursion.jsonl`(정제 무게 3회 연속 이탈)
- 서비스 계정 인증: API 키(환경변수) — 사람 세션과 분리, 역할 `INTEGRATION`

## 4. DB — `0022_ls_received.up.sql`
```sql
linesim.received_event(event_id text pk, source text, event_type text, payload jsonb,
  received_at timestamptz, processed_at timestamptz, result text, error_code text)
```

## 5. 백엔드
| 파일 | 역할 |
|---|---|
| `internal/linesim/domain/external_event.go` | 외부 형식 검증 (도메인 모델 아님 — ACL 내부 타입) |
| `internal/linesim/app/{receive,translator,ports}.go` | 번역·실행 |
| `internal/linesim/adapter/http/handler.go` | 수신 API |
| `cmd/linesim-replay/main.go` | 재생기 |

## 6. API
| 메서드 | 경로 | 역할 | 성공 |
|---|---|---|---|
| POST | `/api/v1/linesim/events` (단건 또는 배열) | INTEGRATION | 200 [{event_id, result}] |
| GET | `/api/v1/linesim/events?result=REJECTED` | ADMIN | 200 수신 로그 |

## 7. 화면
- `/admin/integration/linesim`: 수신 로그(시각·유형·결과·오류 코드), 거부 건 필터
- 배치 실행 화면·IPC 화면: 자동 입력 값에 "LineSim" 출처 배지

## 8. 시험
- 단위: 번역 표(유형별), 잘못된 형식 거부
- 통합: `TestLS_REQ001_ReplayNormalRun_StepsAndIpcRecorded`, `TestLS_DuplicateEvent_Ignored`, `TestLS_DomainBlock_LoggedAndContinues`
- 시나리오: `ipc_excursion.jsonl` 재생 → 시나리오 ③과 같은 결과(일탈 1, 보류)
- 화면: 출처 배지
- D07 배정 추가 시험(`docs/design/09-test-plan.md` §7): `TestLS_REQ002_RawPayloadStored_ResultRecorded`

## 9. 완료 조건
- [ ] 재생기로 시나리오 ③ 재현
- [ ] LineSim 외부 타입이 `internal/linesim` 밖으로 나가지 않음 (archtest R2로 자동 보장 — 외부 타입은 contract에 두지 않는다)
- [ ] 외부 이벤트 형식 문서 `docs/design/linesim-mvp0-format.md` (LineSim 프로젝트와 공유)

## 10. 하지 않는 것
LineSim 본판 실시간 연동·OPC UA(V1), 자동 서명.

## 11. AI 지시문
```
(C01 §5 공통 머리말)
작업: T-LS01 LineSim MVP-0 재생.
외부 이벤트 타입은 linesim 패키지 안에만 존재하고, 번역 후에는 BT `StepCommands`·QC `IpcCommands` contract 명령 포트만 호출해라(ACL, D03).
LineSim 외부 타입은 linesim/domain 또는 app 내부에만 두고 contract에 노출하지 마라(archtest R2가 막는다).
ipc_excursion.jsonl 시나리오 파일을 만들고, 재생 결과가 시나리오 ③ 시험과 같은 상태가 되는지 검증해라.
```
