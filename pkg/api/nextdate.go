package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func afterNow(now string, date time.Time) bool {
	t, _ := time.Parse(DATA_FORMAT, now)
	return date.After(t)
}

func NextDate(now string, dstart string, repeat string) (string, error) {

	var current_time time.Time
	var err error

	if now == "" {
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

	if repeat == "" {
		return "", fmt.Errorf("repeat string is empty")
	}

	repeat_arr := strings.Split(repeat, " ")
	var interval int

	switch repeat_arr[0] {
	case "y":
		interval = 0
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
		if afterNow(current_time.Format(DATA_FORMAT), date) {
			break
		}
	}

	return date.Format(DATA_FORMAT), nil
}
