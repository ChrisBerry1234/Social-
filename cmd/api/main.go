package main

import (
	"log"
	"net/http"
)

func main() {
	app := &application{
		config: {
			addr: 8080,
		}
	}
	log.Fatal(app.run())
}