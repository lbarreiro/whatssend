package main

import (
	"fmt"
	"log"
	"os"

	"whatssend/internal/app"
)

var Version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("WhatsSend", Version)
		return
	}

	log.Println("Starting WhatsSend...")

	a, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
