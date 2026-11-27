CREATE INDEX IF NOT EXISTS books_catalog_tag1 ON books(status, has_content, tag1);
CREATE INDEX IF NOT EXISTS books_author ON books(author);
CREATE INDEX IF NOT EXISTS books_title_author ON books(title, author);
