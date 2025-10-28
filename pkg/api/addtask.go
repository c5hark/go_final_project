package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/c5hark/go_final_project/pkg/db"
)

type apiError struct {
	Error string `json:"error"`
}

type idResponse struct {
	ID string `json:"id"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	b, err := json.Marshal(data)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"json marshal error: %v"}`, err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(b); err != nil {
		return
	}
}

// afterNow проверяет, находится ли день t после текущей даты
func afterNow(now, t time.Time) bool {
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return n.After(t)
}

// checkDate исправляет дату задачи: если задача пустая или прошла, то она обновляется на текущую или следующую дату для повторяющихся задач
func checkDate(task *db.Task) error {
	now := time.Now().UTC()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("date format error: %v", err)
	}

	if t.Before(now.Truncate(24 * time.Hour)) {
		if task.Repeat == "" {
			task.Date = now.Format(dateFormat)
		} else {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("invalid repeat rule: %v", err)
			}
			task.Date = nextDate
		}
	}
	return nil
}

// addTaskHandler обрабатывает POST-запрос на добавление новой задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: fmt.Sprintf("json decode error: %v", err)})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "title is required"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: fmt.Sprintf("date validation error: %v", err)}) //здесь напиши через error: bla bla bla
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("db error %v", err)})
		return
	}

	writeJSON(w, http.StatusOK, idResponse{ID: fmt.Sprintf("%d", id)})
}
