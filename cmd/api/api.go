package main

import (
	"log"
	"net/http"
)

type application struct {
	config config
}

type config struct {
	addr string
}

func (app *application) mount() *http.ServeMux {
	mux := http.NewServeMux()

	return mux
}

func (app *application) run() error {
	mux := http.NewServeMux()

	srv := http.Server{
		Addr:    app.config.addr,
		Handler: mux,
	}

	log.Printf("server has started at %s", app.config.addr)

	return srv.ListenAndServe()
}
