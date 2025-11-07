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
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(next))
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"Ошибка получения задачи"}`, http.StatusBadRequest)
		return
	}
	task, err := GetTask(id)
	if err != nil {
		http.Error(w, `{"error":"Ошибка получения задачи"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)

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
	fmt.Println(res) //del
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, `{"error":"Ошибка формирования json"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if task.Title == "" {
		w.Write([]byte(`{"error":"Не указан заголовок задачи"}`))
		return
	}

	if checkDate(&task) != nil {
		w.Write([]byte(`{"error":"Некорректный формат или неправильная дата"}`))
		return
	}

	err = UpdateTask(&task)
	if err != nil {
		http.Error(w, `{"error":"Ошибка обновления задачи"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`"{}"`))
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"Ошибка получения задачи"}`, http.StatusBadRequest)
		return
	}
	err := DeleteTask(id)
	if err != nil {
		http.Error(w, `{"error":"Ошибка удаления задачи"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`"{}"`))
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	}

}

// func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
// 	id := r.URL.Query().Get("id")
// 	if id == "" {
// 		http.Error(w, `{"error":"Ошибка получения задачи"}`, http.StatusBadRequest)
// 		return
// 	}
// 	task, err := GetTask(id)
// 	if err != nil {
// 		http.Error(w, `{"error":"Ошибка получения задачи"}`, http.StatusBadRequest)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(task)

// }

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := Tasks()
	if err != nil {
		w.Write([]byte(`{"error":"Ошибка получения списка задач"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)

}

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	//http.HandleFunc("/api/task/done", taskDoneHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.Handle("/", http.FileServer(http.Dir("web/")))
}
