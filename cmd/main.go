package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "SERVER: ", log.LstdFlags|log.Lshortfile)

	// Создаем сервер
	s := server.NewServer(logger)

	// Запускаем сервер и обрабатываем ошибку
	err := s.Server.ListenAndServe()
	if err != nil {
		logger.Fatal("Ошибка при запуске сервера: ", err)
	}
}
