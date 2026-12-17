# HT 보관시간 (`internal/holdtime`)

> 목적: HT 보관시간 컨텍스트 안내 — 책임·애그리거트·관련 문서 위치. 작업: S01(골격), 내용은 각 T-HT* 작업에서 보강.

**책임:** 중간 제품 보관 시간 시계, 경고·초과, QA 예외 승인

| 항목 | 내용 |
|---|---|
| 애그리거트 | HoldClock |
| 제공 포트 (`contract/ports.go`) | `docs/design/04-context-map.md` §5 |
| 필요 포트 (`app/ports.go`) | `docs/design/05-domain-model.md` §2 |
| 발행·구독 이벤트 | `docs/design/04-context-map.md` §4 |
| 불변식·상태 | `docs/design/05-domain-model.md` §2, `docs/design/06-state-machines.md` |
| DB 스키마 | `holdtime` (`docs/design/08-erd.md`) |
| 담당 작업 | `docs/tasks/03_구현/08_보관시간/` |
