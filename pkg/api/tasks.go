package api

import (
	"net/http"

	"v1/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	limit := 50
	tasks, err := db.Tasks(limit, search)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := struct {
		Tasks []*db.Task `json:"tasks"`
	}{
		Tasks: tasks,
	}
	writeJSON(w, response, http.StatusOK)
}
