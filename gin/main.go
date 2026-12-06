package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	//创建一个默认引擎，自带 logger 和 Recovery
	router := gin.Default()

	//加载模板文件
	router.LoadHTMLGlob("gin/templates/*")

	//结构体
	type Msg struct {
		Title   string
		Desc    string
		Content string
	}

	//配置路由
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":   "pong",
			"data_time": time.Now(),
		})
		fmt.Println("hi-------------------------------------------------------------------")
	})
	router.GET("/testJson", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "hello",
			"datatime": time.Now(),
		})
		fmt.Println("/hello 请求成功")
	})
	router.GET("/testString", func(c *gin.Context) {
		c.String(200, "这是测试1")
	})
	router.POST("/testPost", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "ok",
		})
	})
	router.GET("/testJson1", func(c *gin.Context) {
		a := &Msg{
			Title:   "标题",
			Desc:    "描述",
			Content: "测试内容",
		}
		c.JSON(200, a)
		fmt.Println(a)
	})

	router.GET("/index", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "这是index页面",
		})
	})
	router.GET("/shop", func(c *gin.Context) {
		c.HTML(200, "shop.html", gin.H{
			"title": "这是shop页面",
		})
	})

	router.GET("/getTest", func(c *gin.Context) {
		userName := c.Query("userName")
		userPassword := c.Query("userPassword")
		fmt.Printf("服务器接收到请求\nusername:%v\tuserpassword:%v\n", userName, userPassword)
	})
	//启动路由
	router.Run(":8000")
}
