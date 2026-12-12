package main

import (
	"fmt"

	"github.com/alishabelln/go-url-shortener/handler"
	"github.com/alishabelln/go-url-shortener/store"
	"github.com/alishabelln/go-url-shortener/web"
	"github.com/gin-gonic/gin"
)

// setupRouter registers all routes. It is separate from main() so the
// routes can be tested without starting the server or Redis.
func setupRouter() *gin.Engine {
	r := gin.Default()

	// Frontend: the web page at "/" and its CSS/JS under "/static/".
	// Gin matches the fixed path "/static/..." before the "/:shortUrl" wildcard,
	// so these files are never treated as short links.
	r.GET("/", func(c *gin.Context) {
		c.Data(200, "text/html; charset=utf-8", web.IndexHTML)
	})
	r.StaticFS("/static", web.StaticFS())

	r.GET("/api", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to the URL Shortener API",
		})
	})

	r.POST("/create-short-url", func(c *gin.Context) {
		handler.CreateShortUrl(c)
	})

	r.GET("/:shortUrl", func(c *gin.Context) {
		handler.HandleShortUrlRedirect(c)
	})

	return r
}

func main() {
	r := setupRouter()

	store.InitializeStore()

	err := r.Run(":9808")
	if err != nil {
		panic(fmt.Sprintf("Failed to start the web server - Error: %v", err))
	}

}
