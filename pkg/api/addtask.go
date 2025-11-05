package api

import (
	"final_project/pkg/db"
	"strconv"
)

func AddTask(t db.Task) string {
	id, _ := taskStore.Add(t)
	return strconv.FormatInt(id, 10)
}
