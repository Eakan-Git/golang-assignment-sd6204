package server

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files/v2"
)

//go:embed openapi.yaml
var openAPISpec []byte

// swaggerInit replaces the bundled initializer, which loads a demo API.
const swaggerInit = `window.onload = () => {
  window.ui = SwaggerUIBundle({
    url: "openapi.yaml",
    dom_id: "#swagger-ui",
    deepLinking: true,
    presets: [SwaggerUIBundle.presets.apis],
  });
};
`

// registerSwagger serves Swagger UI at /swagger/ and the API specification at
// /swagger/openapi.yaml.
func registerSwagger(router *gin.Engine) {
	assets := http.StripPrefix("/swagger", http.FileServerFS(swaggerfiles.FS))

	router.GET("/swagger/*file", func(c *gin.Context) {
		switch c.Param("file") {
		case "/openapi.yaml":
			c.Data(http.StatusOK, "application/yaml", openAPISpec)
		case "/swagger-initializer.js":
			c.Data(http.StatusOK, "text/javascript; charset=utf-8", []byte(swaggerInit))
		default:
			assets.ServeHTTP(c.Writer, c.Request)
		}
	})
}
