package main

import (
	"log"

	"whatssend/internal/app"
)

func main() {
	log.Println("Starting WhatsSend...")

	a, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
