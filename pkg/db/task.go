package db

import "fmt"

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

func (s TaskStore) Add(t Task) (int64, error) {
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

func (s TaskStore) Tasks(limit int) ([]*Task, error) {
	query := `SELECT * FROM scheduler ORDER BY date DESC LIMIT $1`
	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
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
