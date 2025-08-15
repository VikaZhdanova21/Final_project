package api

import (
	"first/3107/internal/storage"
	"net/http"
)

type TasksResp struct {
	Tasks []*storage.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := storage.Tasks(50)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
