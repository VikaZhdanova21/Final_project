package main

import (
	"first/3107/config"
	"first/3107/internal/app"
	"first/3107/internal/storage"
	"fmt"
	"net/http"
	"os"
)

func main() {
	// Настраиваем БД перед сервером
	cfg := config.Load()
	taskStorage, err := storage.NewSqlLiteStorage(cfg.DBPath)
	if err != nil {
		panic(err)
	}
	// Закрываем соединение при завершении
	defer taskStorage.Close()

	server := app.NewServer(taskStorage)
	port := os.Getenv("PORT")
	if port == "" {
		port = "7540"
	}
	fmt.Printf("Сервер запущен на порту %s\n", port)
	if err := http.ListenAndServe(":"+port, server); err != nil {
		fmt.Printf("Ошибка при запуске сервера: %s", err.Error())
		return
	}
}
