package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
	"v1/pkg/db"
)

// writeJSON записывает данные в формате JSON с указанным кодом статуса
func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// writeJSONError отвечает за возврат ответа с ошибкой в формате JSON
func writeJSONError(w http.ResponseWriter, msg string, status int) {
	writeJSON(w, map[string]string{"error": msg}, status)
}

// validateAndAdjustDate корректирует и проверяет дату задачи согласно правилам
func validateAndAdjustDate(tsk *db.Task) error {

	//Присвоение значения для пустой даты
	now := time.Now()
	if tsk.Date == "" {
		tsk.Date = now.Format(DateForm)
	}

	//Проверяем формат даты
	t, err := time.Parse(DateForm, tsk.Date)
	if err != nil {
		return errors.New("invalid date format, expected YYYYMMDD")
	}

	//Проверка правила повторения, если задано
	if tsk.Repeat != "" {
		nextDateStr, err := NextDate(now, tsk.Date, tsk.Repeat)
		if err != nil {
			//Ошибка в правиле или дате
			return errors.New("invalid repeat rule: " + err.Error())
		}
		//Дата меньше сегодняшней - используем следующую дату
		if afterNow(now, t) {
			tsk.Date = nextDateStr
		}
	} else {

		//Правила нет и дата меньше сегодняшней - устанавливаем сегодняшнюю дату
		if afterNow(now, t) {
			tsk.Date = now.Format(DateForm)
		}
	}

	return nil
}

// addTaskHandler обрабатывает POST-запрос на добавление задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	//Декодировка JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	//Проерка обязательного поля `title`
	if task.Title == "" {
		writeJSONError(w, "Title's required", http.StatusBadRequest)
		return
	}
	//Обаботка правил повторения и длаты
	if err := validateAndAdjustDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	//Добавление задачи к БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, "Database error"+err.Error(), http.StatusInternalServerError)
		return
	}
	//Ответ успешен - все проверки пройдены
	response := map[string]string{"id": strconv.FormatInt(id, 10)}
	writeJSON(w, response, http.StatusOK)
}

// getTaskHandler обрабатывает GET-запросы
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "id is required", http.StatusBadRequest)
		return
	}

	tsk, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if tsk == nil {
		writeJSONError(w, "task not found", http.StatusNotFound)
		return
	}
	writeJSON(w, tsk, http.StatusOK)
}

// updateTaskHandler обрабатывает PUT-запросы
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var tsk db.Task

	if err := json.NewDecoder(r.Body).Decode(&tsk); err != nil {
		writeJSONError(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if tsk.ID == "" {
		writeJSONError(w, "id is required", http.StatusBadRequest)
		return
	}
	if tsk.Title == "" {
		writeJSONError(w, "title is required", http.StatusBadRequest)
		return
	}
	if err := validateAndAdjustDate(&tsk); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := db.UpdateTask(&tsk); err != nil {
		if err.Error() == "task not found" {
			writeJSONError(w, "task not found", http.StatusNotFound)
		} else {
			writeJSONError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}

// deleteTaskHandler обрабьатывает DELETE-запросы
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "id is required", http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if err.Error() == "task not found" {
			writeJSONError(w, "task not found", http.StatusNotFound)
		} else {
			writeJSONError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}

// taskHandler обрабатывает запросы к ../api/task.., в зависимости от метода
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
