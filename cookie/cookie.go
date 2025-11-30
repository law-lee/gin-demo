package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/cookie", func(c *gin.Context) {
		cookie, err := c.Cookie("gin_cookie")
		if err != nil {
			cookie = "NotSet"
			c.SetCookie("gin_cookie", "test", 100, "/", "localhost", false, true)
		}

		fmt.Printf("Cookie value: %s \n", cookie)
		c.JSON(200, gin.H{
			"cookie": cookie,
		})
	})

	router.Run(":8080")
}