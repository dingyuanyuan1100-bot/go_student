package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 模型挪到包级别，增加表名绑定
type Useraccount struct {
	UserID    uint   `gorm:"column:user_id;type:bigint"`
	StudentID string `gorm:"column:student_id;type:varchar(32)"`
	Nickname  string `gorm:"column:nickname;type:varchar(32)"`
	CreatedAt string `gorm:"column:created_at;type:varchar(32)"`
	UpdatedAt string `gorm:"column:updated_at;type:varchar(32)"`
}

func (Useraccount) TableName() string {
	return "dorm_accounts"
}

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("gin/templates/*")

	type Msg struct {
		Title   string
		Desc    string
		Content string
	}
	type UserInfo struct {
		Username     string `form:"username"`
		Userpassword string `form:"userpassword"` // 去掉空格
	}

	// 数据库连接
	dsn := "root:123456@tcp(127.0.0.1:3306)/dorm_sign_prod_bak20261208?charset=utf8mb4&parseTime=true&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	err = db.AutoMigrate(&Useraccount{})
	if err != nil {
		panic("迁移失败: " + err.Error())
	}

	// 原有路由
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

	apiGroup := router.Group("/middle")
	apiGroup.Use(func(c *gin.Context) {
		println("分组中间件——前")
		c.Next()
		println("分组中间件——后")
	})
	apiGroup.GET("/only",
		func(c *gin.Context) {
			println("中间件1")
			c.Next()
			println("中间件2")
		},
		func(c *gin.Context) {
			println("程序执行中")
			c.JSON(200, gin.H{"msg": "OK"})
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

	router.GET("/cache",
		func(c *gin.Context) {
			c.Set("username", "无误")
			c.Next()
		},
		func(c *gin.Context) {
			v, ok := c.Get("username")
			if ok {
				fmt.Printf("拿到 %v\n", v)
			} else {
				fmt.Println("没有拿到")
			}
		},
	)

	router.MaxMultipartMemory = 8 << 20
	router.POST("/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.String(http.StatusBadRequest, "获取文件失败：%v", err)
			return
		}
		log.Println(file.Filename)
		dst := "./" + file.Filename
		err = c.SaveUploadedFile(file, dst)
		if err != nil {
			c.String(http.StatusBadRequest, "文件保存失败：%v", err)
			return
		}
		log.Println("文件保存成功")
	})

	// 查询全部用户接口
	router.GET("/user/list", func(c *gin.Context) {
		var list []Useraccount
		if err := db.Find(&list).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"msg": "查询失败", "err": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": list})
	})

	router.GET("/user/find", func(c *gin.Context) {
		sid := c.Query("student_id")
		var list []Useraccount
		if err := db.Where("student_id=?", sid).Find(&list).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"msg": "查询失败", "err": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": list})
	})

	log.Println("server run on :8000")
	err = router.Run(":8000")
	if err != nil {
		log.Fatal(err)
	}
}
