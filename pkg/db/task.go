package db

import (
	"database/sql"
	"fmt"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask - добавляет новую задачу в таблицу scheduler
func AddTask(task *Task) (int64, error) {
	const q = `
	INSERT INTO scheduler (date, title, comment, repeat)
	VALUES ($1, $2, $3, $4)
`
	res, err := DB.Exec(q, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Tasks - возвращает список задач, максимум "limit" штук
func Tasks(limit int, search string) ([]*Task, error) {
	var rows *sql.Rows
	var err error

	if search == "" {
		const q = `
			SELECT id, date, title, comment, repeat
			FROM scheduler
			ORDER BY date DESC
			LIMIT $1`
		rows, err = DB.Query(q, limit)
		if err != nil {
			return nil, err
		}
	} else {
		if d, parsErr := time.Parse("02.01.2006", search); parsErr == nil {
			dateStr := d.Format("20060102")
			const q = `
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE date = $1
				ORDER BY date DESC
				LIMIT $2`
			rows, err = DB.Query(q, dateStr, limit)
			if err != nil {
				return nil, err
			}
		} else {
			like := fmt.Sprintf("%%%s%%", search)
			const q = `
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE title LIKE $1 OR COMMENT LIKE $2
				ORDER BY date DESC
				LIMIT $3`
			rows, err = DB.Query(q, like, like, limit)
			if err != nil {
				return nil, err
			}
		}
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []*Task{}
	}
	return tasks, nil
}

// GetTask возвращает задачу по ее id
func GetTask(id string) (*Task, error) {
	const q = `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE id = $1`
	var task Task
	err := DB.QueryRow(q, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return &task, nil
}

// UpdateTask обновляет данные по существующей задачи по ее id
func UpdateTask(id string, task *Task) error {
	const q = `
		UPDATE scheduler
		SET date = $1, title = $2, comment = $3, repeat = $4
		WHERE id = $5`

	res, err := DB.Exec(q, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}
