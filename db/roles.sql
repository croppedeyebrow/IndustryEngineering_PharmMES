-- 목적: DB 역할 준비(여러 번 실행해도 안전) — 마이그레이션이 아니라 관리자 계정으로 `pwsh scripts/task.ps1 up`이 실행한다.
-- 기능: mes_migrator(DDL·DB 소유·시험 DB 생성용 CREATEDB)와 mes_app(업무 DML만)을 만들고 비밀번호를 맞춘다.
--       비밀번호는 psql 변수(:'migrator_password', :'app_password')로 받는다 — 저장소에 비밀번호를 두지 않기 위해(T-PL01 결정 1).
-- 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: scripts/task.ps1, db/migrations/0001_pl_init.up.sql, docs/design/08-erd.md §0-3
\set ON_ERROR_STOP on

SELECT 'CREATE ROLE mes_migrator' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'mes_migrator') \gexec
SELECT 'CREATE ROLE mes_app' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'mes_app') \gexec

ALTER ROLE mes_migrator WITH LOGIN NOSUPERUSER CREATEDB NOCREATEROLE PASSWORD :'migrator_password';
ALTER ROLE mes_app      WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'app_password';

-- 마이그레이션이 스키마를 만들 수 있도록 DB 소유자를 mes_migrator로 (public 스키마의 schema_migrations 표도 여기서 만든다)
ALTER DATABASE pharmmes OWNER TO mes_migrator;
-- 앱 역할은 public에 아무것도 만들지 못한다
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
