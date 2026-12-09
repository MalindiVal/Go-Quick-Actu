package routes

import (
	"github.com/gin-gonic/gin"

	"goquickactu/controllers"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/articles", controllers.GetArticles)
	r.GET("/sources", controllers.GetSources)
	r.GET("/sources/logo", controllers.GetSourceLogo)
	r.GET("/topics", controllers.GetTopics)
	r.GET("/trending", controllers.GetTrending)
	r.GET("/trending/social", controllers.GetSocialTrending)
	r.GET("/videos", controllers.GetVideos)
	r.GET("/factchecks", controllers.GetFactChecks)
	r.GET("/synthesis", controllers.GetSynthesis)
	r.GET("/synthesis/topic", controllers.GetTopicSynthesis)
	r.GET("/synthesis/country", controllers.GetCountrySynthesis)
	r.GET("/countries", controllers.GetCountries)
	r.GET("/votes", controllers.GetVotes)
	r.GET("/digest", controllers.GetDigest)
	r.POST("/digest", controllers.RequireAPIKey(), controllers.GenerateDigest)
	r.POST("/aggregate", controllers.RequireAPIKey(), controllers.AggregateArticles)
	return r
}
