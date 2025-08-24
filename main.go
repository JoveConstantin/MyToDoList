package main

import (
	"log"
	"os"

	"github.com/JoveConstantin/MyToDoList/pkg/db"
	Server "github.com/JoveConstantin/MyToDoList/pkg/server"
	//server "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	storage := db.GetStorage()
	if storage != nil {
		defer storage.Close() // Закрываем соединение при выходе
	}

	logger := log.New(os.Stdout, "SERVER: ", log.LstdFlags|log.Lshortfile)
	server := Server.NewServer(logger)
	if err := server.Run(); err != nil {
		logger.Fatal("Server failed: ", err)
	}
}
