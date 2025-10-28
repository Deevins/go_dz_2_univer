package main

import (
	"log"
)

func main() {
	srv := api.NewServer(":8080")
	if err := srv.Start(); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
