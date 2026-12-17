package main

import (
	"log"

	"github.com/joho/godotenv"

	"goquickactu/controllers"
	"goquickactu/db"
	"goquickactu/internal/article"
	"goquickactu/internal/sources"
	"goquickactu/logos"
	"goquickactu/parlement"
	"goquickactu/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file loaded: %v", err)
	}

	if _, err := db.Connect(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Initialisation du module Article
	articleRepo := article.NewDAORepository()
	articleService := article.NewService(articleRepo)
	// Les synthèses les plus consultées sont écrites d'avance.
	articleService.AfterAggregation(controllers.PrewarmSyntheses)
	articleHandler := article.NewHandler(articleService)

	sourcesService := sources.NewService()
	sourcesHandler := sources.NewHandler(sourcesService)

	r := routes.SetupRouter(articleHandler, sourcesHandler)

	// Les logos des sources sont lus sur leurs sites en arrière-plan.
	sites := make([]string, 0, len(sources.FeedSources))
	for _, s := range sources.FeedSources {
		sites = append(sites, s.Site)
	}
	logos.Warm(sites)

	// Actualisation des votes parlementaires.
	parlement.Start()

	// Enregistrement des routes Article
	// À intégrer dans SetupRouter ou via une fonction d'enregistrement.
	_ = articleHandler

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
