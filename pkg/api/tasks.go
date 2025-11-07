package api

import (
	"final_project/pkg/db"
	"strconv"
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

func AddTask(t db.Task) string {
	id, err := taskStore.Add(t)
	if err != nil {
		return ""
	}
	return strconv.FormatInt(id, 10)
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

func Tasks() (TaskResp, error) {
	tasks, err := taskStore.Tasks(50)
	if err != nil {
		return TaskResp{}, err
	}
	return TaskResp{Tasks: tasks}, nil
}
