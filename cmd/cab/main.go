package main

import (
	"flag"
	"log"

	"taxi/trip"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	app := trip.New("data/trips.json", "page")
	log.Fatal(app.Listen(*addr))
}
