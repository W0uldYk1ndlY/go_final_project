package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func (s TaskStore) Get(id string) (*Task, error) {
	t := Task{}
	query := "SELECT * FROM scheduler WHERE id = $1"
	err := s.db.QueryRow(query, id).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (s TaskStore) Add(t *Task) (int64, error) {
	var id int64
	query := `INSERT INTO scheduler (Date, Title, Comment, Repeat) VALUES ($1, $2, $3, $4)`
	res, err := s.db.Exec(query, t.Date, t.Title, t.Comment, t.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func (s TaskStore) Update(t *Task) error {
	query := `UPDATE scheduler SET Date = $1, Title = $2, Comment = $3, Repeat = $4 WHERE id = $5`
	res, err := s.db.Exec(query, t.Date, t.Title, t.Comment, t.Repeat, t.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func (s TaskStore) Delete(id string) error {
	query := `DELETE FROM scheduler WHERE id = $1`
	res, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for deleting task`)
	}
	return nil
}

func (s TaskStore) Tasks(search string, date string, limit int) ([]*Task, error) {

	var rows *sql.Rows
	var err error

	switch {
	case date != "" && search == "":
		query := `SELECT * FROM scheduler WHERE date = $1 ORDER BY date DESC LIMIT $2`
		rows, err = s.db.Query(query, date, limit)
		if err != nil {
			return nil, err
		}
	case date == "" && search != "":
		search = "%" + search + "%"
		query := `SELECT * FROM scheduler WHERE title LIKE $1 OR comment LIKE $1 ORDER BY date DESC LIMIT $2`
		rows, err = s.db.Query(query, search, limit)
		if err != nil {
			return nil, err
		}
	case date == "" && search == "":
		query := `SELECT * FROM scheduler ORDER BY date DESC LIMIT $1`
		rows, err = s.db.Query(query, limit)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("error: Incorrect parameters")
	}

	tasks := []*Task{}
	for rows.Next() {
		t := Task{}
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &t)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil

}
