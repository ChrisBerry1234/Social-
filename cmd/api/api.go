package main

import (
	"net/http"
)

type application struct {
	config  *Config
	addr string
}

type config struct {
	add string
}

//Methods
func (app *application) mount() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/health", app.healthCheckHandler)
	return mux
}
func (app *application) run(mux *http.ServeMux) error {

	//starting server
	srv: &http.Server{
		Addr: app.config.addr,
		Handler: mux, 
		WriteTimeout: time.Second * 30, 
		ReadTimeout:  time.Second * 10,
		IdleTimeout: time.Minute
	}
	//logger to monitor server in terminal 
	log.Printf("Starting server on %s", app.config.addr)

	return srv.ListenAndServe()
}