package sources

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/logos"
)

const sourceLogoTimeout = 20 * time.Second

const sourcePoliticalNote = "Ces orientations sont des caractérisations indicatives et simplifiées, à but de transparence, et ne constituent pas un jugement définitif."

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetSources(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"sources": h.service.GetAll(),
		"note":    sourcePoliticalNote,
	})
}

func (h *Handler) GetSourceLogo(c *gin.Context) {
	name := c.Query("name")

	site, found := h.service.GetSiteByName(name)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "source inconnue : " + name,
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		sourceLogoTimeout,
	)
	defer cancel()

	logo, err := logos.Get(ctx, site)

	switch {
	case errors.Is(err, logos.ErrNotFound):
		c.Header("Cache-Control", "public, max-age=3600")
		c.JSON(http.StatusNotFound, gin.H{
			"error": "pas de logo pour " + name,
		})
		return

	case errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled):
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error": "le site de la source ne répond pas",
		})
		return

	case err != nil:
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "le site de la source ne répond pas : " + err.Error(),
		})
		return
	}

	c.Header("Cache-Control", "public, max-age=604800")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, logo.ContentType, logo.Data)
}
