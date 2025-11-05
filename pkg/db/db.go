package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `CREATE TABLE scheduler(
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  date CHAR(8) NOT NULL DEFAULT "",
  title VARCHAR(128) NOT NULL,
  comment TEXT NOT NULL DEFAULT "",
  repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX date ON scheduler (date);`

type TaskStore struct {
	db *sql.DB
}

func NewTaskStore(db *sql.DB) TaskStore {
	return TaskStore{db: db}
}

func Init(dbFile string) (*sql.DB, error) {

	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}

	db, err := sql.Open("sqlite", dbFile)

	if err != nil {
		return nil, err
	}

	if install {
		db.Exec(schema)
	}

	return db, nil

}
