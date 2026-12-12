package handler

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/alishabelln/go-url-shortener/shortener"
	"github.com/alishabelln/go-url-shortener/store"
	"github.com/alishabelln/go-url-shortener/web"
	"github.com/gin-gonic/gin"
)

type UrlCreationRequest struct {
	LongUrl string `json:"long_url" binding:"required"`
	UserId  string `json:"user_id" binding:"required"`
}

// isValidHttpUrl accepts only absolute http/https URLs with a host,
// so the redirect endpoint can never send users to e.g. "javascript:" or "file:" URLs.
func isValidHttpUrl(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func CreateShortUrl(c *gin.Context) {
	var creationRequest UrlCreationRequest
	if err := c.ShouldBindJSON(&creationRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !isValidHttpUrl(creationRequest.LongUrl) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "long_url must be a valid http:// or https:// URL"})
		return
	}

	shortUrl := shortener.GenerateShortLink(creationRequest.LongUrl, creationRequest.UserId)
	store.SaveUrlMapping(shortUrl, creationRequest.LongUrl, creationRequest.UserId)

	host := "http://localhost:9808/"
	c.JSON(200, gin.H{
		"message":   "short url created successfully",
		"short_url": host + shortUrl,
	})

}

func HandleShortUrlRedirect(c *gin.Context) {
	shortUrl := c.Param("shortUrl")
	initialUrl, err := store.RetrieveInitialUrl(shortUrl)
	if errors.Is(err, store.ErrNotFound) {
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", web.NotFoundHTML)
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to look up short url"})
		return
	}
	c.Redirect(http.StatusFound, initialUrl)
}
