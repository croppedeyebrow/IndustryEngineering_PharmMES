-- 목적: 컨텍스트별 스키마 15개와 앱 역할 기본 권한(08-erd §0-3). mes_migrator로 실행한다.
-- 기능: 스키마 생성, mes_app에 USAGE, 앞으로 mes_migrator가 만들 테이블·시퀀스의 기본 권한
--       (업무 스키마 SELECT·INSERT·UPDATE, platform은 DELETE까지, audit은 SELECT·INSERT만). 역할 자체는 db/roles.sql.
-- 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: db/roles.sql, docs/design/08-erd.md §0-3, internal/archtest(R8)
CREATE SCHEMA platform;
CREATE SCHEMA audit;
CREATE SCHEMA identity;
CREATE SCHEMA signature;
CREATE SCHEMA recipe;
CREATE SCHEMA batch;
CREATE SCHEMA material;
CREATE SCHEMA dispensing;
CREATE SCHEMA equipment;
CREATE SCHEMA holdtime;
CREATE SCHEMA quality;
CREATE SCHEMA deviation;
CREATE SCHEMA genealogy;
CREATE SCHEMA linesim;
CREATE SCHEMA review;

GRANT USAGE ON SCHEMA platform, audit, identity, signature, recipe, batch, material, dispensing,
  equipment, holdtime, quality, deviation, genealogy, linesim, review TO mes_app;

-- 업무 스키마: 읽기·추가·수정 (DELETE 없음 — NFR-REL-002. DRAFT 레시피 자식 테이블 DELETE는 T-RC01에서 표 단위로)
ALTER DEFAULT PRIVILEGES IN SCHEMA identity, signature, recipe, batch, material, dispensing,
  equipment, holdtime, quality, deviation, genealogy, linesim, review
  GRANT SELECT, INSERT, UPDATE ON TABLES TO mes_app;
-- platform(outbox·inbox·멱등성 키): 보존 기간 정리를 위해 DELETE 포함
ALTER DEFAULT PRIVILEGES IN SCHEMA platform GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO mes_app;
-- audit: 추가만(INV-AU-8). 트리거 이중 방어는 T-AU01
ALTER DEFAULT PRIVILEGES IN SCHEMA audit GRANT SELECT, INSERT ON TABLES TO mes_app;
-- 시퀀스(감사 seq 등)
ALTER DEFAULT PRIVILEGES IN SCHEMA platform, audit, identity, signature, recipe, batch, material, dispensing,
  equipment, holdtime, quality, deviation, genealogy, linesim, review
  GRANT USAGE, SELECT ON SEQUENCES TO mes_app;
