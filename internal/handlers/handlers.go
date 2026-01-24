package handlers

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleMain(w http.ResponseWriter, r *http.Request) {
	// Open the file
	file, err := os.Open("index.html")
	if err != nil {
		http.Error(w, "Ошибка при открытии файла index.html", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Create a buffer and read the file into it
	var buf bytes.Buffer
	_, err = io.Copy(&buf, file)
	if err != nil {
		http.Error(w, "Ошибка при копировании данных из файла", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка при получении файла из формы", http.StatusInternalServerError)
		return
	}

	defer file.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, file)
	if err != nil {
		http.Error(w, "Ошибка при копировании файла", http.StatusInternalServerError)
		return
	}

	s := service.Convert(buf.String())

	uploadFilename := header.Filename
	ext := filepath.Ext(uploadFilename)

	fileName := time.Now().Format("2006-01-02_15-04-05") + ext
	out, err := os.Create(fileName)

	if err != nil {
		http.Error(w, "Ошибка при создании временного файла", http.StatusInternalServerError)
		return
	}

	defer out.Close()

	_, err = out.WriteString(s)
	if err != nil {
		http.Error(w, "Ошибка при записи в файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(s))

}
