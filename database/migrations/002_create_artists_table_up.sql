CREATE TABLE artists (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL
);

CREATE TABLE albums_new (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  artist_id TEXT NOT NULL,
  price REAL NOT NULL,
  FOREIGN KEY (artist_id) REFERENCES artists(id)
);

INSERT INTO albums_new (id, title, artist, price)
SELECT id, title, artist, price FROM albums;

DROP TABLE albums;

ALTER TABLE albums_new RENAME TO albums