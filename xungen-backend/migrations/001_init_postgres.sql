CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  open_id VARCHAR(128) NOT NULL UNIQUE,
  union_id VARCHAR(128),
  nickname VARCHAR(80),
  avatar VARCHAR(512),
  phone VARCHAR(32),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS families (
  id VARCHAR(36) PRIMARY KEY,
  name VARCHAR(120) NOT NULL,
  invite_code VARCHAR(12) NOT NULL UNIQUE,
  creator_id BIGINT NOT NULL REFERENCES users(id),
  member_count INTEGER NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS family_members (
  id BIGSERIAL PRIMARY KEY,
  family_id VARCHAR(36) NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'member')),
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (family_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_family_members_user_id ON family_members(user_id);

CREATE TABLE IF NOT EXISTS ancestors (
  id VARCHAR(36) PRIMARY KEY,
  family_id VARCHAR(36) NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  name VARCHAR(120) NOT NULL,
  birth_year VARCHAR(20),
  death_year VARCHAR(20),
  life_summary TEXT,
  created_by BIGINT NOT NULL REFERENCES users(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ancestors_family_id ON ancestors(family_id);

CREATE TABLE IF NOT EXISTS graves (
  id BIGSERIAL PRIMARY KEY,
  ancestor_id VARCHAR(36) NOT NULL UNIQUE REFERENCES ancestors(id) ON DELETE CASCADE,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  altitude DOUBLE PRECISION,
  accuracy DOUBLE PRECISION,
  locked_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ancestor_media (
  id BIGSERIAL PRIMARY KEY,
  ancestor_id VARCHAR(36) NOT NULL REFERENCES ancestors(id) ON DELETE CASCADE,
  type VARCHAR(20) NOT NULL CHECK (type IN ('image', 'voice', 'avatar')),
  url VARCHAR(1024) NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ancestor_media_ancestor_id ON ancestor_media(ancestor_id);

CREATE TABLE IF NOT EXISTS offline_packets (
  id BIGSERIAL PRIMARY KEY,
  family_id VARCHAR(36) NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  version VARCHAR(32) NOT NULL,
  data_hash VARCHAR(128) NOT NULL,
  generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_offline_packets_family_id ON offline_packets(family_id);
