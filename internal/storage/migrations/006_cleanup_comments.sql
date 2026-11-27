DROP TABLE IF EXISTS comments;

CREATE INDEX IF NOT EXISTS books_approved_content ON books(status, has_content, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS ratings_popularity_score ON rating_snapshots(popularity DESC, score DESC, book_id DESC);
CREATE INDEX IF NOT EXISTS ratings_xiancao ON rating_snapshots(xiancao_count DESC, score DESC, book_id DESC);
