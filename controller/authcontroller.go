package controller

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func SignIn() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("Signin")
	}
}

func SignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("Signup")
	}

}
