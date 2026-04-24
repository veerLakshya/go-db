package main

import (
	"flag"
	"log"

	"github.com/veerLakshya/go-db/config"
	"github.com/veerLakshya/go-db/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "host", "0.0.0.0", "host for the go-db server")
	flag.IntVar(&config.Port, "port", 7379, "port for go-db server")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Println("starting go-db")
	server.RunSyncTCPServer()
}
