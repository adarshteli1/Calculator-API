package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	addr     string
	grpcAddr string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Logger)

	//PUBLIC routes

	router.Route("/v1", func(r chi.Router) {
		r.Post("/cal", app.calculater)
	})
	return router
}

func (app *application) run(mux http.Handler) {

	//CHI server
	srv := &http.Server{
		Addr:         app.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
	}
	log.Printf("Server starting on http://localhost%s", app.addr)

	log.Fatal(srv.ListenAndServe())

}
