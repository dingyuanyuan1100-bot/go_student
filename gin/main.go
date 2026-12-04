package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	//创建一个默认引擎，自带 logger 和 Recovery
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":   "pong",
			"data_time": time.Now(),
		})
		fmt.Println("hi-------------------------------------------------------------------")
	})
	router.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "hello",
			"datatime": time.Now(),
		})
		fmt.Println("/hello 请求成功")
	})
	router.GET("/test1", func(c *gin.Context) {
		c.String(200, "这是测试1")
	})
	router.Run(":8000")
}
