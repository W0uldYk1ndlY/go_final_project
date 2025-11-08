package api

import (
	"encoding/json"
	"final_project/pkg/db"
	"final_project/pkg/utils"
	"fmt"
	"net/http"
	"strings"
)

const DATA_FORMAT = "20060102"

var taskStore db.TaskStore

func SetStore(s db.TaskStore) {
	taskStore = s
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	//TODO перенести синтаксическую и структурную валидацию в транспорт
	now := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if strings.TrimSpace(task.Title) == "" {
		http.Error(w, `{"error":"Не указан заголовок задачи"}`, http.StatusBadRequest)
		return
	}

	if CheckDate(&task) != nil {
		http.Error(w, `{"error":"Некорректный формат или неправильная дата"}`, http.StatusBadRequest)
		return
	}

	str, err := AddTask(&task)
	if err != nil {
		http.Error(w, `{"error":"Возникла ошибка при добавлении задачи"}`, http.StatusBadRequest)
		return
	}
	res := fmt.Sprintf(`{"id":%s}`, str)

	w.Write([]byte(res))
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, `{"error":"Ошибка формирования json"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if strings.TrimSpace(task.Title) == "" {
		http.Error(w, `{"error":"Не указан заголовок задачи"}`, http.StatusBadRequest)
		return
	}

	if CheckDate(&task) != nil {
		http.Error(w, `{"error":"Некорректный формат или неправильная дата"}`, http.StatusBadRequest)
		return
	}

	err = UpdateTask(&task)
	if err != nil {
		http.Error(w, `{"error":"Ошибка обновления задачи"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{}`))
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
	w.Write([]byte(`{}`))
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

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"Некорректный ID"}`, http.StatusBadRequest)
		return
	}
	err := TaskDone(id)
	if err != nil {
		http.Error(w, `{"error":"Ошибка выполнения задачи"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{}`))

}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	search = utils.Sanitize(search)

	tasks, err := Tasks(search)
	if err != nil {
		http.Error(w, `{"error":"Ошибка получения списка задач"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)

}

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task/done", taskDoneHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.Handle("/", http.FileServer(http.Dir("web/")))
}
