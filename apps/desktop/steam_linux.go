package main

import (
	"log"
	"lunabox/backend/bootstrap"
)

func runSteamMode(arg string) bool {
	if arg != "--headless" {
		return false
	}
	if err := bootstrap.RunSteamHost(); err != nil {
		log.Fatal(err)
	}
	return true
}
