package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"nplot/internal/calculator"
)

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	addr := fmt.Sprintf("localhost:%d", *port)
	log.Printf("nplot is running at http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, calculator.Handler()))
}
