// @title           Zaza E-Commerce API Documentation
// @version         1.0.0
// @description     API Server untuk Sistem Zaza E-Commerce.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Zaza Support
// @contact.url    http://www.zaza.com/support

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8081
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"
	"zaza/internal/bootstrap" // Pastikan nama module di go.mod adalah 'zaza'
)

func main() {

	if err := bootstrap.Run(); err != nil {
		log.Fatal(err)
	}

}