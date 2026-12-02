-- Initial local dev database setup
-- Restricted audit writer role (cannot UPDATE or DELETE on audit_log)
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'mindwell_app') THEN
    CREATE ROLE mindwell_app NOLOGIN;
  END IF;
END
$$;
