package main

import (
	"github.com/c5hark/go_final_project/pkg/api"
	"log"
	"net/http"
	"os"

	"github.com/c5hark/go_final_project/pkg/db"
)

func main() {
	dbFile := os.Getenv("DB_FILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal("error initializing database: %v", err)
	}

	webDir := "./web"
	address := os.Getenv("TODO_PORT")
	if address == "" {
		address = "7540"
	}

	api.Init()

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	log.Printf("Server of starts on " + address)
	err = http.ListenAndServe(":"+address, nil)
	if err != nil {
		log.Fatal(err)
	}
}
