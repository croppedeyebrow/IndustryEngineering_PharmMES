# SG 전자서명 (`internal/signature`)

> 목적: SG 전자서명 컨텍스트 안내 — 책임·애그리거트·관련 문서 위치. 작업: S01(골격), 내용은 각 T-SG* 작업에서 보강.

**책임:** 서명 의미 3종과 대상 해시 바인딩, 서명 검증

| 항목 | 내용 |
|---|---|
| 애그리거트 | Signature |
| 제공 포트 (`contract/ports.go`) | `docs/design/04-context-map.md` §5 |
| 필요 포트 (`app/ports.go`) | `docs/design/05-domain-model.md` §2 |
| 발행·구독 이벤트 | `docs/design/04-context-map.md` §4 |
| 불변식·상태 | `docs/design/05-domain-model.md` §2, `docs/design/06-state-machines.md` |
| DB 스키마 | `signature` (`docs/design/08-erd.md`) |
| 담당 작업 | `docs/tasks/03_구현/11_전자서명/` |
