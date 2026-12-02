package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Bashirofficial/olx-api/internal/config"
	"github.com/Bashirofficial/olx-api/internal/db"
	"github.com/Bashirofficial/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	_, err := db.Connect(cfg.DatabseUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	fmt.Println("database connected...")
	fmt.Println("starting server on port...")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	// err := http.ListenAndServe(":8090", mux)

	// if err != nil {
	// 	log.Fatalf("Server failed: %v", err)
	// }

	// ## Another clean way to handle the error is to use log.Fatal, which will log the error and exit the program.
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
