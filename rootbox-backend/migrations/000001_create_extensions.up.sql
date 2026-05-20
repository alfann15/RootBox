-- Required PostgreSQL extensions for RootBox

-- pgcrypto: untuk gen_random_uuid() (built-in di PG 13+)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- pg_trgm: untuk fuzzy search filename (trigram similarity)
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
