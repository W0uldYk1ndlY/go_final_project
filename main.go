package main

import (
	"final_project/pkg/api"
	"final_project/pkg/db"
	"final_project/pkg/server"
	"log"
	"os"
)

func main() {

	logger := log.New(os.Stdout, "LOG:", 0)

	dbase, err := db.Init("scheduler.db")
	if err != nil {
		log.Fatalf("error while opening the database: %s", err.Error())
	}
	defer dbase.Close()

	api.SetStore(db.NewTaskStore(dbase))

	api.Init()
	srv := server.NewServer(logger)

	if err := srv.Server.ListenAndServe(); err != nil {
		log.Fatalf("error while starting the server: %s", err.Error())
		return
	}

}
