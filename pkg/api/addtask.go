package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if err := validateTask(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"id": strconv.FormatInt(id, 10),
	})
}

func validateTask(task *db.Task) error {
	if strings.TrimSpace(task.Title) == "" {
		return errors.New("не указан заголовок задачи")
	}

	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(db.DateFormat)
	}

	date, err := time.Parse(db.DateFormat, task.Date)
	if err != nil {
		return errors.New("неверный формат даты")
	}

	var next string

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if afterNow(now, date) {
		if task.Repeat == "" {
			task.Date = now.Format(db.DateFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}
