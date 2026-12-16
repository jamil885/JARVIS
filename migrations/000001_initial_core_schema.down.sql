-- DESTRUCTIVE: this rollback drops all initial JARVIS data.
DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS auth_sessions;
DROP TABLE IF EXISTS users;
