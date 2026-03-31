package main

//go test -run ^TestApp$ ./tests
//http://localhost:7540/

import (
	"log"
	"os"
	"v1/pkg/db"
	"v1/pkg/server"
)

func main() {
	//Определение пути к БД
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	//Инициализация БД
	if err := db.Init(dbFile); err != nil {
		log.Fatal("DB initialization error", err)
	}
	defer db.GlobDB.Close()

	//Запуск сервера
	if err := server.Start(); err != nil {
		log.Fatal("Server starting error: ", err)
	}
}
