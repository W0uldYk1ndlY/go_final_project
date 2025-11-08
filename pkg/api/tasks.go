package api

import (
	"final_project/pkg/db"
	"final_project/pkg/utils"
	"strconv"
	"strings"
)

type TaskResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func GetTask(id string) (*db.Task, error) {
	task, err := taskStore.Get(id)
	if err != nil {
		return nil, err
	}
	return task, err
}

func AddTask(t *db.Task) (string, error) {
	id, err := taskStore.Add(t)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

func UpdateTask(t *db.Task) error {
	err := taskStore.Update(t)
	if err != nil {
		return err
	}
	return nil
}

func DeleteTask(id string) error {
	err := taskStore.Delete(id)
	if err != nil {
		return err
	}
	return nil
}

func TaskDone(id string) error {
	task, err := GetTask(id)
	if err != nil {
		return err
	}
	if strings.TrimSpace(task.Repeat) == "" {
		err := DeleteTask(id)
		if err != nil {
			return err
		}
		return nil
	}

	d, err := NextDate("", task.Date, task.Repeat)

	if err != nil {
		return err
	}
	task.Date = d

	err = UpdateTask(task)
	if err != nil {
		return err
	}

	return nil
}

func Tasks(search string) (TaskResp, error) {
	search = utils.Sanitize(search)
	date, err := FormatDate(search)
	if err == nil {
		search = ""
	}
	tasks, err := taskStore.Tasks(search, date, 50)
	if err != nil {
		return TaskResp{}, err
	}
	return TaskResp{Tasks: tasks}, nil
}
