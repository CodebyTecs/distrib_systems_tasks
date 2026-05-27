package main

import (
	"log"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/app"
)

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
