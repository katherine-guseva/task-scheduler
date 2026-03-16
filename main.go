package main

import (
	"log"
	"net/http"

	"final-project/pkg/api"
	"final-project/pkg/db"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatalf("failed to initialized db: %v", err)
	}
	defer db.Close()

	api.Init()

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := ":7540"
	log.Printf("Server starting on http://localhost%s", port)
	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("server startup error: %v", err)
	}
}
