// Package server assembles the HTTP router.
package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Eakan-Git/golang-assignment-sd6204/internal/product"
)

func NewRouter(products *product.Handler) *gin.Engine {
	router := gin.New()
	_ = router.SetTrustedProxies(nil) // log the real peer, not X-Forwarded-For
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})
	products.Register(router.Group("/products"))
	registerSwagger(router)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"message": "route not found"})
	})
	return router
}
