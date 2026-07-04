package main

import (
	"chlo2d/kivi/server"
	"chlo2d/kivi/storage"
	"log"
)

func main() {
	store := storage.NewMemoryStorage()
	srv := server.New(":6379", store)

	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
