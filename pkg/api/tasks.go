package api

import (
	"net/http"

	"github.com/JoveConstantin/MyToDoList/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	tasks, err := db.GetTasks(50)
	if err != nil {
		writeJSONError(w, "ошибка при получении задач: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJSON(w, TasksResp{Tasks: tasks}, http.StatusOK)
}
