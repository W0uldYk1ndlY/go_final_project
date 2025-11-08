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

	dbPath, ok := os.LookupEnv("TODO_DBFILE")

	if ok {
		_, err := os.Stat(dbPath)
		if err != nil && !os.IsNotExist(err) {
			logger.Println("Incorrect dbPath. Fallback to default value ('./scheduler.db')")
			dbPath = "scheduler.db"
		}
	} else {
		dbPath = "scheduler.db"
	}

	dbase, err := db.Init(dbPath)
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
