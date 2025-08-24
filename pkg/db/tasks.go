package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id,omitempty"`
	Date    string `json:"date,omitempty"`
	Title   string `json:"title,omitempty"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func New(db *sql.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) AddTask(task *Task) (int64, error) {
	if s.db == nil {
		return 0, fmt.Errorf("база данных не инициализирована")
	}
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := s.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (s *Storage) Tasks(limit int) ([]*Task, error) {
	if s.db == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}
	query := `SELECT id, date, title, comment, repeat FROM scheduler 
	          ORDER BY date ASC, id ASC 
	          LIMIT ?`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования задачи: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при обработке результатов: %w", err)
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

func (s *Storage) GetTask(id int64) (*Task, error) {
	if s.db == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var task Task
	err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("задача не найдена")
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка получения задачи: %w", err)
	}
	return &task, nil
}

func (s *Storage) UpdateTask(task *Task) error {
	if s.db == nil {
		return fmt.Errorf("база данных не инициализирована")
	}
	query := `UPDATE scheduler SET date=?, title=?, comment=?, repeat=? WHERE id=?`
	res, err := s.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("некорректный id")
	}
	return nil
}

func (s *Storage) DeleteTask(id int64) error {
	if s.db == nil {
		return fmt.Errorf("база данных не инициализирована")
	}
	query := `DELETE FROM scheduler WHERE id=?`
	res, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func (s *Storage) UpdateDate(id int64, next string) error {
	if s.db == nil {
		return fmt.Errorf("база данных не инициализирована")
	}
	query := `UPDATE scheduler SET date=? WHERE id=?`
	res, err := s.db.Exec(query, next, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}
