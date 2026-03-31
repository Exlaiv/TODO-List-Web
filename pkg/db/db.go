package db

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

// GlobDB Глобальная переменная для хранения идентификатора открытой базы данных
var GlobDB *sql.DB

//Определите строковую константу schema с SQL командами для создания таблицы scheduler и индекса по колонке date.

const schema = `
CREATE TABLE scheduler (
id INTEGER PRIMARY KEY AUTOINCREMENT,
date CHAR(8) NOT NULL DEFAULT "",
title VARCHAR(255) NOT NULL DEFAULT "",
comment TEXT NOT NULL DEFAULT "",
repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX idx_date ON scheduler(date);
`

// Init создает или открывает БД по указанному пути dbFile
func Init(dbFile string) error {
	var dbExist bool
	if _, err := os.Stat(dbFile); err != nil {
		if os.IsNotExist(err) {
			dbExist = true //Файл отсутствует, талица требует создания
		} else {
			return err //Иная ошибка
		}
	}

	//Открытие БД
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	//Проверка соединения
	if err = db.Ping(); err != nil {
		db.Close()
		return err
	}

	//Выполнение schema, если файл только что был создан
	if dbExist {
		log.Println("dbFile not found, creating new table 'scheduler': ")
		_, err = db.Exec(schema)
		if err != nil {
			db.Close()
			return err
		}
		log.Println("Table created succsessfully")
	}

	//Сохранение соединения в глобальную переменную
	GlobDB = db
	return nil
}

func AddTask(tsk *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?,?,?,?)`
	res, err := GlobDB.Exec(query, tsk.Date, tsk.Title, tsk.Comment, tsk.Repeat)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return id, err
}
