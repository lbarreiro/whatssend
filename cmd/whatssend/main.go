package main

import (
	"log"

	"whatssend/internal/app"
)

func main() {
	a, err := app.New("config/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting WhatsSend...")

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
