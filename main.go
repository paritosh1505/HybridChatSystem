package main

import (
	"os"
	routeEntry "restaurantmanagement/route"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	PORT := os.Getenv("PORT")
	ginDefault := gin.Default()
	routeEntry.AuthRoute(ginDefault)
	routeEntry.UserRoute(ginDefault)

	ginDefault.Run(PORT)
}
