package route

import (
	controller "restaurantmanagement/controller"

	"github.com/gin-gonic/gin"
)

func AuthRoute(incomingReq *gin.Engine) {
	incomingReq.GET("/signin", controller.SignIn())
}
