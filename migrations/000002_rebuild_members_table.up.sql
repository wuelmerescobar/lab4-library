DROP TABLE IF EXISTS members CASCADE;

CREATE TABLE members (
  member_id BIGSERIAL PRIMARY KEY,
  membership_type_id BIGINT NOT NULL,
  home_branch_id BIGINT NOT NULL,
  card_number TEXT UNIQUE NOT NULL,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  email TEXT NOT NULL,
  phone TEXT,
  address TEXT,
  status TEXT NOT NULL,
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL
);

/* Indexes for performance optimization */
CREATE INDEX IF NOT EXISTS idx_members_email ON members(email);
CREATE INDEX IF NOT EXISTS idx_members_card_number ON members(card_number);