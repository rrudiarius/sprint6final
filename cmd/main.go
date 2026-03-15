package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime|log.Lshortfile)

	// Создаем сервер с помощью функции из пакета server
	srv := server.Router(logger)

	// Запускаем сервер
	logger.Println("Запуск сервера на порту 8080")
	if err := srv.StartServer(); err != nil {
		logger.Fatal("Ошибка при запуске сервера: ", err)
	}
}
