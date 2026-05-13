package main

import (
	"fmt"
	"net/http"

	"github.com/Salih04/go_project/internal/handlers"
	"github.com/go-chi/chi/v5" // go mod tidy'yle yükleyebilirsin
	log "github.com/sirupsen/logrus"
)

func main() { // Logger: When we print something out, we get the file and the line number.

	log.SetReportCaller(true)
	var r *chi.Mux = chi.NewRouter()
	handlers.Handler(r)

	fmt.Println("Starting GO API service...")

	err := http.ListenAndServe("localhost:8000", r)
	if err != nil {
		log.Error(err)
	}
}
