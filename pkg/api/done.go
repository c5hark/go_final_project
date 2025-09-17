package api

import (
	"github.com/c5hark/go_final_project/pkg/db"
	"net/http"
	"strings"
	"time"
)

// taskDoneHandler обрабатывает POST запрос api/task/done. Отмечает задачу как выполненную
// если задача не выполнена, то удаляет ее, если она периодическая то рассчитывает следующую дату выполнения и отправляет эти данные в поле Date в базе
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "missing id"})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	if task == nil {
		writeJSON(w, http.StatusNotFound, apiError{Error: "task not found"})
		return
	}
	if strings.TrimSpace(task.Repeat) == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}
	next, err := NextDate(timeNowUTC(), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	if err := db.UpdateDate(next, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// timeNowUTC возвращает текущее время в UTC
func timeNowUTC() time.Time {
	return time.Now().UTC()
}
