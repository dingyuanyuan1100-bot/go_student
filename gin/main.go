package main

import (
	"fmt"
	"net/http"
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

	type UserInfo struct {
		Username     string `form:"username"`
		Userpassword string `form:"userpassword"`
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
	router.POST("/getUser", func(c *gin.Context) {
		user := UserInfo{}
		err := c.ShouldBind(&user)
		if err != nil {
			fmt.Printf("code:400, msg:%v\n", err.Error())
			c.JSON(400, gin.H{
				"msg": err.Error(),
			})
		} else {
			fmt.Printf("code:%d, msg:%v\n", http.StatusOK, user)
			c.JSON(http.StatusOK, gin.H{
				"msg": user,
			})
		}
	})

	//分组中间件
	apiGroup := router.Group("/middle")
	//全局中间件
	apiGroup.Use(func(c *gin.Context) {
		println("全局中间件——前")
		c.Next()
		println("全局中间件——后")
	})
	//单一中间件
	apiGroup.GET("/only",
		func(c *gin.Context) {
			println("中间件1")
			c.Next()
			println("中间件2")
		},
		func(c *gin.Context) {
			println("程序执行中")
			c.JSON(200, gin.H{
				"msg": "OK",
			})
		},
	)
	apiGroup.GET("/abort",
		func(c *gin.Context) {
			println("中间件——前")
			c.Abort()
			println("中间件——后")
			return
		},
		func(c *gin.Context) {
			println("中间件1——前")
			c.Next()
			println("中间件1——后")
		},
		func(c *gin.Context) {
			println("中间件2——前")
			println("中间件2——后")
		},
	)

	//启动路由
	router.Run(":8000")
}
