package api

import (
	"encoding/json"
	"final_project/pkg/db"
	"fmt"
	"net/http"
	"time"
)

const DATA_FORMAT = "20060102"

var taskStore db.TaskStore

func SetStore(s db.TaskStore) {
	taskStore = s
}

func checkDate(task *db.Task) error {
	now := time.Now().Format(DATA_FORMAT)

	var next string
	var t time.Time
	var err error

	if task.Date != "" {
		t, err = time.Parse(DATA_FORMAT, task.Date)
		if err != nil {
			return err
		}
	}

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now
		} else {
			task.Date = next
		}
	}

	task.Date = now
	return nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	//TODO перенести синтаксическую и структурную валидацию в транспорт
	now := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		//w.WriteHeader(http.StatusBadRequest)
		//_, _ = w.Write([]byte(""))
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = w.Write([]byte(next))
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Println(task) //del
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if task.Title == "" {
		w.Write([]byte(`{"error":"Не указан заголовок задачи"}`))
		return
	}

	if checkDate(&task) != nil {
		w.Write([]byte(`{"error":"Некорректный формат или неправильная дата"}`))
		return
	}

	str := AddTask(task)
	res := fmt.Sprintf(`{"id":%s}`, str)

	w.Write([]byte(res))
	fmt.Println(str) //del
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	}

}

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.Handle("/", http.FileServer(http.Dir("web/")))
}
