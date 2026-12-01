package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Bashirofficial/olx-api/internal/config"
)

func main() {
	cfg := config.MustLoad()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {

		// Order of Header and WriteHeader matters. WriteHeader must be called before writing the body.
		// Once Header is flushed or written, it cannot be modified. So, set the header first, then call WriteHeader, and finally write the body.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"OK"}`)) // Normal string converts to []byte automatically
	})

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
