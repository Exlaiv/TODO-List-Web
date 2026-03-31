package server

import (
	"log"
	"net/http"
	"os"

	"v1/pkg/api"
)

// Start запускает сервер HTTP, регистрирует API и раздает статические файлы
func Start() error {

	api.Init()

	//Если существует переменная окружения TODO_PORT, сервер при старте должен слушать порт со значением этой переменной, если нет - порт 7540.
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	//

	webDir := "./web"
	fileServer := http.FileServer(http.Dir(webDir)) //раздача файлов в папке Web (спасибо разработчику Front-end'а, ибо я тут ничего не понимаю)
	http.Handle("/", fileServer)                    //обработка запросов, начинающихся с '/'

	// Запуск сервера.

	log.Printf("Server started at port %s", port)
	return http.ListenAndServe(":"+port, nil)
}
