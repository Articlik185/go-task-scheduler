package api

import (
	"net/http"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
)

const tasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	search := r.URL.Query().Get("search")
	tasks, err := db.Tasks(tasksLimit, search)
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}
