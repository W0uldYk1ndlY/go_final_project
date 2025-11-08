package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Server struct {
	logger *log.Logger
	Server *http.Server
}

func NewServer(logger *log.Logger) *Server {
	handler := http.DefaultServeMux
	port, ok := os.LookupEnv("TODO_PORT")
	srvAddr := "localhost:7540"

	if ok {
		num, err := strconv.Atoi(port)
		if err != nil || num > 65535 || num < 0 {
			fmt.Println("error: Incorrect port number. Fallback to default value (7540)")
		} else {
			srvAddr = "localhost:" + port
			fmt.Println("Using address:", srvAddr)
		}
	}

	server := &http.Server{
		Addr:         srvAddr,
		Handler:      handler,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	newServer := Server{
		logger: logger,
		Server: server,
	}

	return &newServer
}
