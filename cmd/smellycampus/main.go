// Command smellycampus serves the Storrs Odor Watch site.
package main

import (
	"log"
	"os"

	"smellycampus/internal/server"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4567"
	}
	addr := ":" + port

	log.Printf("listening on %s", addr)
	if err := server.New().ListenAndServe(addr); err != nil {
		log.Fatal(err)
	}
}
