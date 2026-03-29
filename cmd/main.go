package main

import (
	"log"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/net-cat.git/internal/app"
)

const (
	connLimit   = 10
	defaultPort = "8989"
)

func main() {
	var port string

	switch len(os.Args) {
	case 1:
		port = defaultPort
	case 2:
		port = os.Args[1]
	default:
		log.Printf("[USAGE]: %s $port", os.Args[0])
		os.Exit(1)
	}

	application, err := app.New(port, connLimit)
	if err != nil {
		log.Fatal(err)
	}
	defer application.Stop()

	err = application.Start()
	if err != nil {
		log.Fatal(err)
	}
}
