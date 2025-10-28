package api

import (
	"encoding/json"
	"github.com/c5hark/go_final_project/pkg/db"
	"net/http"
)

// Init регистрирует все маршруты API и связывает их с обработчиками
func Init() {
	http.HandleFunc("/api/nextdate", HandlerOfNextDate)
	http.HandleFunc("/api/signin", signInHandler)
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/tasks", auth(tasksHandler))
	http.HandleFunc("/api/task/done", auth(taskDoneHandler))
}

// taskHandler обрабатывает все запросы к эндпоинту /api/task в зависимости от HTTP-метода.
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		editTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	default:

		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
	}
}

// getTaskHandler возвращает одну задачу по ID, если ID пустой - выдает ошибку 400, если задачи нет - 404
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "id is empty"})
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
	writeJSON(w, http.StatusOK, task)
}

// deleteTaskHandler удаляет задачу по ID, если задача удалена, то выдает пустой JSON {}
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "id is empty"})
		return
	}
	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// editTaskHandler редактирует текущую задачу, проверяя наличие ID и заголовка и далее обновляя поля, сохраняет в базу
func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "title is empty"})
		return
	}
	exist, err := db.GetTask(task.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	if exist == nil {
		writeJSON(w, http.StatusNotFound, apiError{Error: "task not found"})
		return
	}

	upd := *exist
	if task.Date != "" {
		upd.Date = task.Date
	}
	upd.Title = task.Title
	if task.Comment != "" {
		upd.Comment = task.Comment
	}
	if task.Repeat != "" {
		upd.Repeat = task.Repeat
	}

	if err := checkDate(&upd); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	upd.ID = task.ID
	if err := db.UpdateTask(task.ID, &upd); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
