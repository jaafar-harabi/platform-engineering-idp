package main

import (
	"log"
	"os"

	"github.com/jaafar-harabi/platform-engineering-idp/services/api/internal/http"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := http.NewServer(":" + port)
	log.Printf("api listening on %s", ":"+port)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
