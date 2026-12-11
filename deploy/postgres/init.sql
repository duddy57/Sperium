CREATE ROLE identity_owner LOGIN PASSWORD 'identity_owner';
CREATE ROLE identity_app LOGIN PASSWORD 'identity_app';
CREATE DATABASE identity OWNER identity_owner;

REVOKE ALL ON DATABASE identity FROM PUBLIC;
GRANT CONNECT ON DATABASE identity TO identity_app;

\connect identity
ALTER DEFAULT PRIVILEGES FOR ROLE identity_owner IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO identity_app;
