package db

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT '' CHECK(length(repeat) <= 128)
);

CREATE INDEX IF NOT EXISTS scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	conn, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if _, err := conn.Exec(schema); err != nil {
		return errors.Join(err, conn.Close())
	}
	db = conn
	return nil
}

func Close() error {
	return db.Close()
}
