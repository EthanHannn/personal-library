CREATE TABLE tts_usage (
  period TEXT PRIMARY KEY,
  chars INTEGER NOT NULL DEFAULT 0 CHECK (chars >= 0),
  micro_usd INTEGER NOT NULL DEFAULT 0 CHECK (micro_usd >= 0),
  updated_at INTEGER NOT NULL
);
