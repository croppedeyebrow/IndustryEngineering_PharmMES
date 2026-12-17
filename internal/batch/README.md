# BT 배치실행 (`internal/batch`)

> 목적: BT 배치실행 컨텍스트 안내 — 책임·애그리거트·관련 문서 위치. 작업: S01(골격), 내용은 각 T-BT* 작업에서 보강.

**책임:** 배치 생성·작업지시 발행, 단계 착수·완료, 순서·게이트, 보류, 포장 LOT·포장재 기록

| 항목 | 내용 |
|---|---|
| 애그리거트 | Batch(+Step, BatchHold) |
| 제공 포트 (`contract/ports.go`) | `docs/design/04-context-map.md` §5 |
| 필요 포트 (`app/ports.go`) | `docs/design/05-domain-model.md` §2 |
| 발행·구독 이벤트 | `docs/design/04-context-map.md` §4 |
| 불변식·상태 | `docs/design/05-domain-model.md` §2, `docs/design/06-state-machines.md` |
| DB 스키마 | `batch` (`docs/design/08-erd.md`) |
| 담당 작업 | `docs/tasks/03_구현/04_배치실행/` |
