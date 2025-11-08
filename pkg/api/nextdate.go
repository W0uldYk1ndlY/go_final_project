package api

import (
	"final_project/pkg/db"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func FormatDate(dateStr string) (string, error) {
	date, err := time.Parse("02.01.2006", dateStr)
	if err != nil {
		return "", err
	}
	return date.Format(DATA_FORMAT), nil
}

func CheckDate(task *db.Task) error {
	now := time.Now().Format(DATA_FORMAT)
	taskTime := time.Now()

	var next string
	var err error

	if strings.TrimSpace(task.Date) != "" {
		taskTime, err = time.Parse(DATA_FORMAT, task.Date)
		if err != nil {
			return err
		}
	} else {
		task.Date = now
	}

	if strings.TrimSpace(task.Repeat) != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if nowAfter(now, taskTime) {
		if strings.TrimSpace(task.Repeat) == "" {
			task.Date = now
		} else {
			task.Date = next
		}
	}
	return nil
}

func nowAfter(now string, taskTime time.Time) bool {
	taskTimeStr := taskTime.Format(DATA_FORMAT)
	return now > taskTimeStr
}

func NextDate(now string, dstart string, repeat string) (string, error) {

	var current_time time.Time
	var err error

	if strings.TrimSpace(now) == "" {
		current_time = time.Now()
	} else {
		current_time, err = time.Parse(DATA_FORMAT, now)
		if err != nil {
			return "", err
		}
	}

	date, err := time.Parse(DATA_FORMAT, dstart)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(repeat) == "" {
		return "", fmt.Errorf("repeat string is empty")
	}

	repeat_arr := strings.Split(repeat, " ")
	var interval int

	switch repeat_arr[0] {
	case "y":
	case "d":
		if len(repeat_arr) != 2 {
			return "", fmt.Errorf("repeat string is incorrect")
		}
		interval, err = strconv.Atoi(repeat_arr[1])
		if err != nil {
			return "", err
		}

		if interval > 365 || interval < 1 {
			return "", fmt.Errorf("interval is incorrect")
		}

	default:
		return "", fmt.Errorf("repeat string is incorrect")
	}

	for {
		if repeat_arr[0] == "y" {
			date = date.AddDate(1, 0, 0)
		} else {
			date = date.AddDate(0, 0, interval)
		}
		if !nowAfter(current_time.Format(DATA_FORMAT), date) {
			break
		}

	}

	return date.Format(DATA_FORMAT), nil
}
