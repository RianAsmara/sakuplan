-- Database roles, run by db-init before every migration. Idempotent. Passwords come from the environment.
--   sakuplan_migrator  owns the schema; used by migrations only
--   sakuplan_app       reads and writes rows (API and worker); cannot change the schema
\getenv migrator_pw SAKUPLAN_MIGRATOR_DB_PASSWORD
\getenv app_pw SAKUPLAN_APP_DB_PASSWORD
SELECT current_database() AS db \gset
BEGIN;
SET LOCAL log_statement = 'none';
SET LOCAL log_min_error_statement = 'panic';
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['sakuplan_migrator', 'sakuplan_app'] LOOP
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = r) THEN
      EXECUTE format('CREATE ROLE %I LOGIN NOINHERIT', r);
    END IF;
  END LOOP;
END $$;
ALTER ROLE sakuplan_migrator NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'migrator_pw';
ALTER ROLE sakuplan_app NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'app_pw';

REVOKE ALL ON DATABASE :"db" FROM PUBLIC;
GRANT CONNECT, CREATE ON DATABASE :"db" TO sakuplan_migrator;   -- CREATE: the citext and btree_gist extensions
GRANT CONNECT ON DATABASE :"db" TO sakuplan_app;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA public TO sakuplan_migrator;
GRANT USAGE ON SCHEMA public TO sakuplan_app;
ALTER DEFAULT PRIVILEGES FOR ROLE sakuplan_migrator IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO sakuplan_app;
ALTER DEFAULT PRIVILEGES FOR ROLE sakuplan_migrator IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO sakuplan_app;
COMMIT;
