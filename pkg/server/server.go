package server

import (
	"log"
	"net/http"
	"path/filepath"
	"time"

	api "github.com/JoveConstantin/MyToDoList/pkg/api"
	"github.com/go-chi/chi/v5"
)

const webDir = "./web"

type MyServ struct {
	Logger *log.Logger
	Server *http.Server
	Router *chi.Mux
}

func NewServer(logger *log.Logger) *MyServ {
	myRouter := chi.NewRouter()
	absWebDir, err := filepath.Abs(webDir)
	if err != nil {
		logger.Fatal("Ошибка получения абсолютного пути:", err)
	}
	fileServer := http.FileServer(http.Dir(absWebDir))
	myRouter.Handle("/*", fileServer)

	//myRouter.Handle("/js/", fileServer)
	return &MyServ{
		Logger: logger,
		Router: myRouter,
		Server: &http.Server{
			Addr:         ":7540",
			Handler:      myRouter,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}

func (s *MyServ) Run() error {
	api.Init(s.Router)
	s.Logger.Printf("Serving static files from: %s", webDir)
	s.Logger.Printf("Server running on http://localhost%s", s.Server.Addr)
	return s.Server.ListenAndServe()
}
