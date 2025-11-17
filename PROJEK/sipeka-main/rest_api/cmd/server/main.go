package main

import (
	"log"
	"net/http"

	"sipeka/internal/config"
	"sipeka/internal/router"
)

func main() {
	cfg := config.Load()

	r := router.NewRouter(cfg.DB)

	log.Printf("Server running on port %s\n", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal(err)
	}
}
