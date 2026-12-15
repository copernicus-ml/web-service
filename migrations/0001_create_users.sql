CREATE TABLE users (
  id TEXT PRIMARY KEY NOT NULL,

  clerk_user_id TEXT NOT NULL UNIQUE,

  role TEXT NOT NULL DEFAULT 'user'
    CHECK (role IN ('user', 'admin')),
  
  status TEXT NOT NULL DEFAULT 'active'
    CHECK (status IN ('active', 'suspended')),
  
  plan_code TEXT NOT NULL DEFAULT 'free'
    CHECK (plan_code IN ('free', 'pro')),
  
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),

  updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);