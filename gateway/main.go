package main

import (
	"github.com/Deevins/go_dz_2_univer/gateway/internal/api"
	"log"
)

func main() {
	srv := api.NewServer(":8080")
	if err := srv.Start(); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
