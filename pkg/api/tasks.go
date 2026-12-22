package api

import (
	"net/http"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": "не удалось получить список задач",
		})
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
