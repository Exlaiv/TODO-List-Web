package api

import (
	"net/http"
	"time"
	"v1/pkg/db"
)

// doneTaskHandler обрабатывает POST-запросы
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "id is required", http.StatusBadRequest)
		return
	}

	//Получение задачи
	tsk, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if tsk == nil {
		writeJSONError(w, "task not found", http.StatusNotFound)
		return
	}
	if tsk.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{}, http.StatusOK)
		return
	}
	now := time.Now()
	nextDate, err := NextDate(now, tsk.Date, tsk.Repeat)
	if err != nil {
		writeJSONError(w, "failed to calctulate next date: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := db.UpdateTaskDate(id, nextDate); err != nil {
		writeJSONError(w, "failed to update task date: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
