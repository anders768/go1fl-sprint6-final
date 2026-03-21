package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// В этом пакете вы реализуете два хендлера.

// Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
func HandleMain(w http.ResponseWriter, r *http.Request) { // эндпоинт "/"
	htmlContent, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8") // В заголовок записываем тип контента,
	// у нас это данные в формате HTML.
	w.WriteHeader(http.StatusOK) // так как все успешно, то статус OK
	w.Write(htmlContent)         // пишем содержимое файла в ответ сервера
}

// Второй хендлер для эндпоинта /upload должен выполнять следующие действия:
// 1. Парсить html-форму из файла index.html.
// 2. Получить файл из формы (не забудьте его закрыть).
// 3. Прочитать данные из файла.
// 4. Передать эти данные в функцию автоопределения из пакета service, которую вы создали,
// чтобы получить переконвертируемую строку.
// 5. Создать локальный файл. Эта операция обычно небезопасна и так делать не рекомендуется, но в рамках
// нашего задания хотелось бы более наглядного результата, поэтому мы решились на этот шаг, ради видимого
// результата. А вообще, обычно используют временные файлы.
// 6. Записать в локальный файл результат конвертации строки. Для генерации имени файла вы можете использовать
// время с помощью time.Now().UTC().String(). Чтобы получить расширения файла, используйте filepath.Ext().
// 7. Вернуть результат конвертации строки.

// Там, где это необходимо, обработайте возможные ошибки. Статус при возникновении ошибок http.StatusInternalServerError.

func HandleUpload(w http.ResponseWriter, r *http.Request) { // эндпоинт "/upload"
	// 1. Парсить html-форму из файла index.html.
	r.ParseMultipartForm(10 << 20) // 10 MB

	// 2. Получить файл из формы (не забудьте его закрыть).
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close() // закрываем файл

	// 3. Прочитать данные из файла.
	data, err := os.ReadFile(handler.Filename) // в data - содержимое файла из формы, т.е. слайс байтов
	if err != nil {
		http.Error(w, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}

	// 4. Передать прочитанные данные в функцию автоопределения из пакета service, которую вы создали,
	// чтобы получить переконвертируемую строку.
	invertedString, err := service.InvertString(string(data)) // переконвертированная строка
	if err != nil {
		http.Error(w, "ошибка конвертации строки", http.StatusInternalServerError)
		// 3 варианта вывести текстовое описание ошибки (два из них - под комментариями)
		// w.Write([]byte(fmt.Sprint(err)))
		// fmt.Fprintf(w, fmt.Sprint(err))
		fmt.Fprintf(w, err.Error())
		return
	}

	// 5. Создать локальный файл. Эта операция обычно небезопасна и так делать не рекомендуется, но в рамках
	// нашего задания хотелось бы более наглядного результата, поэтому мы решились на этот шаг, ради видимого
	// результата. А вообще, обычно используют временные файлы.
	// Для генерации имени файла вы можете использовать	время с помощью time.Now().UTC().String().
	// ^не годится из-за ошибки создания, меняем на time.Format()

	// Чтобы получить расширения файла, используйте filepath.Ext().
	// ^непонятно, чьё брать расширение, поэтому будет ".txt"

	// 6. Записать в локальный файл результат конвертации строки.
	name := time.Now().UTC().Format("20060102_150405") + ".txt" // имя локального файла
	if err := os.WriteFile(name, []byte(invertedString), 0755); err != nil {
		http.Error(w, "ошибка создания/записи файла", http.StatusInternalServerError)
		return
	}

	// 7. Вернуть результат конвертации строки.
	// В ответ сервера?
	w.Header().Set("Content-Type", "text/plain; charset=utf-8") // в заголовок записываем тип контента - плоский текст
	w.WriteHeader(http.StatusOK)                                // так как все успешно, то статус OK
	w.Write([]byte(invertedString))                             // пишем результат конвертации строки в ответ сервера
}
