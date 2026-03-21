package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создать логгер.
	flog, err := os.OpenFile("server.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644) // почему 0644, а не 0755, хз
	if err != nil {
		log.Fatal(err)
	}
	defer flog.Close()

	// создаем логгер, который будем использовать
	Logger := log.New(flog, "serv ", log.LstdFlags|log.Lshortfile)

	Logger.Println("Start server")
	// Logger.Println("Finish server")

	// Создать сервер с помощью вашей функции из пакета server и запустить его.
	serverStruct := server.CreateRouter(Logger)
	server := serverStruct.Server // в server - указатель на настроенный экземпляр http.Server

	// Запускаем сервер.
	// Если при запуске сервера возникают ошибки, вывести их с помощью логгера на уровне Fatal.
	log.Println("Starting server on :8080")
	err = server.ListenAndServe()
	if err != nil {
		Logger.Fatal("Server error:", err)
	}
}
