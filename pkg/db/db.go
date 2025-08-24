package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

var storage *Storage

var db *sql.DB

const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128)
);

CREATE INDEX idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка при открытии БД: %w", err)
	}

	if install {
		if _, err := db.Exec(schema); err != nil {
			return fmt.Errorf("ошибка при создании БД: %w", err)
		}
	}
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ошибка соединения с БД: %w", err)
	}
	storage = &Storage{db: db}
	return nil
}

func GetStorage() *Storage {
	return storage
}

func (s *Storage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func AddTask(task *Task) (int64, error) {
	storage := GetStorage()
	if storage == nil {
		return 0, fmt.Errorf("хранилище не инициализировано")
	}
	return storage.AddTask(task)
}

func GetTasks(limit int) ([]*Task, error) {
	storage := GetStorage()
	if storage == nil {
		return nil, fmt.Errorf("хранилище не инициализировано")
	}
	return storage.Tasks(limit)
}

func GetTask(id int64) (*Task, error) {
	storage := GetStorage()
	if storage == nil {
		return nil, fmt.Errorf("хранилище не инициализировано")
	}
	return storage.GetTask(id)
}

func UpdateTask(task *Task) error {
	storage := GetStorage()
	if storage == nil {
		return fmt.Errorf("хранилище не инициализировано")
	}
	return storage.UpdateTask(task)
}

func DeleteTask(id int64) error {
	storage := GetStorage()
	if storage == nil {
		return fmt.Errorf("хранилище не инициализировано")
	}
	return storage.DeleteTask(id)
}

func UpdateDate(id int64, next string) error {
	storage := GetStorage()
	if storage == nil {
		return fmt.Errorf("хранилище не инициализировано")
	}
	return storage.UpdateDate(id, next)
}
