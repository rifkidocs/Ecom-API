package main

import (
	"log"
	"os"
)

func main() {
	cfg := config{
		addr: ":8000",
		db:   dbConfig{},
	}
	api := application{
		config: cfg,
	}

	if err := api.run(api.mount()); err != nil {
		log.Println("Server has failed to start, err:", err)
		os.Exit(1)
	}
}
