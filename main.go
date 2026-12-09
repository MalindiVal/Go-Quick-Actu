package main

import (
	"log"

	"github.com/joho/godotenv"

	"goquickactu/db"
	"goquickactu/logos"
	"goquickactu/routes"
	"goquickactu/sources"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file loaded: %v", err)
	}

	if _, err := db.Connect(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Les logos des sources sont lus sur leurs sites en arrière-plan.
	sites := make([]string, 0, len(sources.FeedSources))
	for _, s := range sources.FeedSources {
		sites = append(sites, s.Site)
	}
	logos.Warm(sites)

	r := routes.SetupRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
