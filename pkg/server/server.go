package server

import (
	"log"
	"net/http"
	"time"
)

type Server struct {
	logger *log.Logger
	Server *http.Server
}

func NewServer(logger *log.Logger) *Server {
	handler := http.DefaultServeMux

	server := &http.Server{
		Addr:         "localhost:7540",
		Handler:      handler,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second}

	newServer := Server{
		logger: logger,
		Server: server,
	}

	return &newServer
}
