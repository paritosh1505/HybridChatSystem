package route

import (
	controller "restaurantmanagement/controller"

	"github.com/gin-gonic/gin"
)

func UserRoute(incomingReq *gin.Engine) {
	incomingReq.GET("/signup", controller.SignUp())
}
