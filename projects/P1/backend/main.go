```go
package main

import (
	"github.com/labstack/gommon/log"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.New()

	r.Use(func(c *gin.Context) {
		log.Println("Middleware de autenticação JWT")
		c.Next()
	})

	r.GET("/employees", func(c *gin.Context) {
		log.Println("Listagem de funcionários")
		// Implementar a listagem de funcionários
	})

	r.POST("/employees", func(c *gin.Context) {
		log.Println("Cadastro de funcionário")
		// Implementar o cadastro de funcionário
	})

	log.Println("Server estávindo...")
	r.Run(":8080")
}
```

