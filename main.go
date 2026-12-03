package main

import (
	"blog/config"
	"blog/handler"
	"blog/middle"
	"blog/modle"
	"blog/pkg"
	"blog/store"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	//读取配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("读取配置失败：%v", err)
	}
	if cfg.Server.Port <= 0 {
		log.Fatal("服务端口必须大于 0")
	}

	jwtManager, err := pkg.NewJWTManager(
		cfg.Auth.JwtServer,
		time.Duration(cfg.Auth.TokenTotalHour)*time.Hour,
	)
	if err != nil {
		log.Fatalf("JWT 配置错误：%v", err)
	}

	//连接数据库
	db, err := gorm.Open(mysql.Open(cfg.Database.Dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败：%v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取底层连接失败：%v", err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(20)           //同时最多打开20个连接
	sqlDB.SetMaxIdleConns(10)           //空闲时保留10个连接开启
	sqlDB.SetConnMaxLifetime(time.Hour) //单条连接最多活一个小时
	log.Println("数据库连接成功")

	if err := db.AutoMigrate(&modle.User{}, &modle.BlogPost{}, &modle.BlogLike{}, &modle.BlogComment{}); err != nil {
		log.Fatalf("迁移数据库失败：%v", err)
	}

	//配置ai
	apiKey := os.Getenv("AI_API_KEY")
	var llm *store.LLMClient
	if apiKey == "" {
		log.Println("目前未设置AI_API_KEY,/ask接口暂不可用")
	} else {
		baseURL := cfg.LLM.BaseURL
		if baseURL == "" {
			baseURL = cfg.LLM.URL
		}
		llm = store.NewLLMClient(baseURL, cfg.LLM.Model, apiKey, time.Duration(cfg.LLM.Timeout)*time.Second)
	}

	//注册路由
	r := gin.Default()
	r.StaticFile("/", "web/index.html")
	r.StaticFile("/dashboard", "web/dashboard.html")
	r.StaticFile("/profile", "web/profile.html")
	r.StaticFile("/plaza", "web/plaza.html")
	r.StaticFile("/ai", "web/ai.html")
	r.StaticFile("/posts/new", "web/post-editor.html")
	r.GET("/posts/:id/edit", func(c *gin.Context) {
		c.File("web/post-editor.html")
	})
	r.GET("/posts/:id/view", func(c *gin.Context) {
		c.File("web/post-view.html")
	})
	r.GET("/author/:id", func(c *gin.Context) {
		c.File("web/author.html")
	})
	r.StaticFile("/theme.css", "web/theme.css")
	r.Static("/picture", "./picture")

	userStore := store.NewUserStore(db)
	blogStore := store.NewBlogStore(db)
	userHandler := handler.NewUserHandler(userStore, blogStore, jwtManager)
	r.POST("/users", userHandler.CreateUser)
	r.POST("/users/login", userHandler.Login)
	r.GET("/authors/:id", userHandler.GetPublicAuthor)

	authenticatedUsers := r.Group("/users")
	authenticatedUsers.Use(middle.Middletoken(jwtManager))
	authenticatedUsers.PUT("/password", userHandler.UpdatePassword)
	authenticatedUsers.GET("/profile", userHandler.GetProfile)
	authenticatedUsers.PUT("/profile", userHandler.UpdateProfile)
	authenticatedUsers.POST("/avatar", userHandler.UploadAvatar)

	blogHandler := handler.NewBlogHandler(blogStore)
	authenticatedComments := r.Group("/comments")
	authenticatedComments.Use(middle.Middletoken(jwtManager))
	authenticatedComments.DELETE("/:commentID", blogHandler.DeleteComment)

	authenticatedBlogs := r.Group("/blogs")
	authenticatedBlogs.Use(middle.Middletoken(jwtManager))
	authenticatedBlogs.GET("", blogHandler.ListMine)
	authenticatedBlogs.GET("/likes", blogHandler.ListLiked)
	authenticatedBlogs.POST("", blogHandler.Create)
	authenticatedBlogs.PUT("/:id", blogHandler.Update)
	authenticatedBlogs.DELETE("/:id", blogHandler.Delete)
	authenticatedBlogs.POST("/:id/like", blogHandler.Like)
	authenticatedBlogs.DELETE("/:id/like", blogHandler.Unlike)
	authenticatedBlogs.POST("/:id/comments", blogHandler.CreateComment)

	r.GET("/plaza/posts", blogHandler.ListPublic)
	r.GET("/blogs/:id/comments", blogHandler.ListComments)

	llmHandler := handler.NewLLMHandler(llm)
	r.GET("/ask", llmHandler.Ask)
	r.POST("/ai/chat", llmHandler.Chat)

	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		log.Fatalf("启动服务失败：%v", err)
	}
}
