package article

import (
	"net/http"

	"goquickactu/models"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) AggregateArticles(c *gin.Context) {
	if !h.service.StartAggregation() {
		c.JSON(http.StatusConflict, gin.H{
			"error": "une agrégation est déjà en cours",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "agrégation lancée en arrière-plan",
	})
}

func (h *Handler) GetArticles(c *gin.Context) {
	articles, err := h.service.GetAllArticles(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "impossible de récupérer les articles",
		})
		return
	}

	if articles == nil {
		articles = []models.Article{}
	}

	c.JSON(http.StatusOK, articles)
}
