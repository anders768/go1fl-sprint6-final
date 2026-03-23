package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// В этом пакете вы реализуете функцию для создания http-сервера, для этого:

// Создайте структуру сервера с полями для логгера (log.Logger) и http-сервера (http.Server).
type ServerStruct struct {
	Logger *log.Logger
	Server *http.Server
}

// Создайте функцию, в которой нужно создать http-роутер (он же маршрутизатор, он же мультиплексор);
// функция принимает log.Logger и возвращает экземпляр структуры вашего сервера.
func CreateRouter(Logger *log.Logger) *ServerStruct {
	mux := http.NewServeMux() // создаём http-роутер

	// Зарегистрируйте ваши хендлеры в http-роутере.
	mux.HandleFunc("/", handlers.HandleMain)
	mux.HandleFunc("/upload", handlers.HandleUpload)

	// Создайте экземпляр структуры http.Server. Для настройки вашего сервера используйте следующие поля:
	// Addr — используйте порт 8080.
	// Handler — передайте ваш http-роутер.
	// ErrorLog — передайте ваш логгер.
	// ReadTimeout — таймаут для чтения. 5 секунд.
	// WriteTimeout — таймаут для записи. 10 секунд.
	// IdleTimeout — таймаут ожидания следующего запроса. 15 секунд.
	NewServer := &http.Server{ // свой экземпляр структуры http.Server
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     Logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Верните ссылку на ваш сервер.
	NewServerStruct := ServerStruct{
		Logger: Logger,
		Server: NewServer,
	}
	return &NewServerStruct
}
