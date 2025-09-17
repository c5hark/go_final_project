package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX idx_scheduler_date ON scheduler(date);
`

// Init инициализирует подключение к базе данных
func Init(dbFile string) error {
	install := false
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		install = true
	}

	database, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	DB = database

	if install {
		if _, err := DB.Exec(schema); err != nil {
			return fmt.Errorf("eror creating of schema: %w", err)
		}
	}
	return nil
}

// DeleteTask удаляет задачу по ее id
func DeleteTask(id string) error {
	res, err := DB.Exec(`DELETE FROM scheduler WHERE id=$1`, id)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return fmt.Errorf("no task with id %s found", id)
	}
	return nil
}

// UpadteDate обновляет дату выполнения задачи по ее id
func UpdateDate(date, id string) error {
	_, err := DB.Exec(`UPDATE scheduler SET date=$1 WHERE id=$2`, date, id)
	return err
}
