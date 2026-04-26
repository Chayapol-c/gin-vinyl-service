DROP TABLE IF EXISTS albums
DROP TABLE IF EXISTS artists

CREATE TABLE albums_rollback (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  artist TEXT NOT NULL,
  price REAL NOT NULL
);

INSERT INTO albums_rollback (id, title, artist, price)
SELECT id, title, artist, price FROM albums

ALTER TABLE albums_rollback RENAME TO albums
