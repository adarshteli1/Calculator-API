package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Unable to Load .env file")
	}
	Addr := os.Getenv("ADDR")
	if Addr == "" {
		Addr = ":8000"
	}

	app := &application{
		addr: Addr,
	}
	mux := app.mount()

	app.run(mux)
}
