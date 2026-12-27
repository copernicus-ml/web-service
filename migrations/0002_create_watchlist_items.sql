CREATE TABLE user_watchlist_items (
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

  symbol TEXT NOT NULL,
  
  created_at INTEGER NOT NULL DEFAULT (unixepoch()),
  
  PRIMARY KEY (user_id, symbol)
);