package api

import (
	"github.com/c5hark/go_final_project/pkg/db"
	"net/http"
)

type TaskResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler - обработчик HTTP GET запроса /api/tasks, он возвращает список задач в формате JSON
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}
	writeJSON(w, http.StatusOK, TaskResp{Tasks: tasks})
}
