package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/JoveConstantin/MyToDoList/pkg/db"
)

type TaskResponse struct {
	ID    int64  `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeJSONError(w, "пустой заголовок", http.StatusBadRequest)
		return
	}
	if err := checkDate(&task); err != nil {
		writeJSONError(w, "ошибка при проверке даты: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := isValidRepeat(task.Repeat); err != nil {
		writeJSONError(w, "некорректное правило повторения", http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, "ошибка при добавлении задачи: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, TaskResponse{ID: id}, http.StatusOK)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	nowStr := now.Format(dateFormat)
	if len(task.Date) == 0 {
		task.Date = nowStr
	}
	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return errors.New("некорректный формат даты")
	}
	var next string
	if task.Repeat == "d 1" {
		task.Date = nowStr
		return nil
	}
	if len(task.Repeat) != 0 {
		next, err = nextDate(now, task.Date, task.Repeat)
	}

	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(dateFormat)
			return nil
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
			return nil
		}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Ошибка формирования ответа", http.StatusInternalServerError)
	}
}

func writeJSONError(w http.ResponseWriter, errorMsg string, statusCode int) {
	writeJSON(w, TaskResponse{Error: errorMsg}, statusCode)
}
