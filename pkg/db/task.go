package db

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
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
