package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(router *chi.Mux) {
	//router.HandleFunc("api/nextdate", nextDayHandler)
	router.Get("/api/nextdate", nextDayHandler)

	router.Post("/api/task", addTaskHandler)
	router.Get("/api/tasks", tasksHandler)

	router.Get("/api/task", getTaskHandler)
	router.Put("/api/task", updateTaskHandler)

	router.Delete("/api/task", deleteTaskHandler)
	router.Post("/api/task/done", doneTaskHandler)
}
