# QC 품질IPC (`internal/quality`)

> 목적: QC 품질IPC 컨텍스트 안내 — 책임·애그리거트·관련 문서 위치. 작업: S01(골격), 내용은 각 T-QC* 작업에서 보강.

**책임:** IPC 입력·규격 판정·연속 이탈 감지

| 항목 | 내용 |
|---|---|
| 애그리거트 | IpcSeries(+IpcResult) |
| 제공 포트 (`contract/ports.go`) | `docs/design/04-context-map.md` §5 |
| 필요 포트 (`app/ports.go`) | `docs/design/05-domain-model.md` §2 |
| 발행·구독 이벤트 | `docs/design/04-context-map.md` §4 |
| 불변식·상태 | `docs/design/05-domain-model.md` §2, `docs/design/06-state-machines.md` |
| DB 스키마 | `quality` (`docs/design/08-erd.md`) |
| 담당 작업 | `docs/tasks/03_구현/09_품질IPC/` |
