package db

import (
	"database/sql"
	"errors"
	"os"
	"strconv"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

type Task struct {
	ID      string
	Date    string
	Title   string
	Comment string
	Repeat  string
}

const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX scheduler_date_idx ON scheduler(date);
`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := err != nil

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}

	return nil
}

func AddTask(t Task) (int64, error) {
	res, err := DB.Exec(
		`INSERT INTO scheduler(date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		t.Date, t.Title, t.Comment, t.Repeat,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func GetTask(id string) (Task, error) {
	var t Task

	n, err := strconv.Atoi(id)
	if err != nil || n < 1 {
		return t, errors.New("invalid id")
	}

	row := DB.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id)
	var intID int64
	err = row.Scan(&intID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return t, errors.New("task not found")
		}
		return t, err
	}
	t.ID = strconv.FormatInt(intID, 10)
	return t, nil
}

func UpdateTask(t Task) error {
	n, err := strconv.Atoi(t.ID)
	if err != nil || n < 1 {
		return errors.New("invalid id")
	}

	res, err := DB.Exec(
		`UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`,
		t.Date, t.Title, t.Comment, t.Repeat, t.ID,
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func DeleteTask(id string) error {
	n, err := strconv.Atoi(id)
	if err != nil || n < 1 {
		return errors.New("invalid id")
	}

	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func Tasks(limit int) ([]Task, error) {
	rows, err := DB.Query(
		`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := []Task{}
	for rows.Next() {
		var t Task
		var intID int64
		if err := rows.Scan(&intID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		t.ID = strconv.FormatInt(intID, 10)
		res = append(res, t)
	}

	return res, rows.Err()
}
