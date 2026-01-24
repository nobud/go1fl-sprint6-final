package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type ServerInstance struct {
	Logger *log.Logger
	Server *http.Server
}

func NewServer(log *log.Logger) *ServerInstance {
	s := &ServerInstance{
		Logger: log,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HandleMain)
	mux.HandleFunc("/upload", handlers.HandleUpload)

	s.Server = &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     log,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 15,
	}

	return s
}
