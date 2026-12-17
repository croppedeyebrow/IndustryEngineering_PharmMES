-- 목적: 0001_pl_init 되돌리기(대칭).
-- 기능: 기본 권한을 거두고 스키마 15개를 지운다(역할은 db/roles.sql 소관이라 남긴다).
-- 도메인: PL 플랫폼  |  작업: T-PL01  |  연관: db/migrations/0001_pl_init.up.sql
ALTER DEFAULT PRIVILEGES IN SCHEMA platform, audit, identity, signature, recipe, batch, material, dispensing,
  equipment, holdtime, quality, deviation, genealogy, linesim, review
  REVOKE ALL ON TABLES FROM mes_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA platform, audit, identity, signature, recipe, batch, material, dispensing,
  equipment, holdtime, quality, deviation, genealogy, linesim, review
  REVOKE ALL ON SEQUENCES FROM mes_app;

DROP SCHEMA review, linesim, genealogy, deviation, quality, holdtime, equipment, dispensing,
  material, batch, recipe, signature, identity, audit, platform CASCADE;
