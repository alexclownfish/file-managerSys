package main

import (
	"file-managerSys/handlers"
	"file-managerSys/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
)

func main() {
	r := gin.Default()
	
	store := cookie.NewStore([]byte("secret-key-change-this"))
	r.Use(sessions.Sessions("session", store))
	
	r.Static("/static", "./static")
	
	r.GET("/login", handlers.LoginPage)
	r.GET("/register", handlers.RegisterPage)
	r.POST("/api/login", handlers.Login)
	r.POST("/api/register", handlers.Register)
	
	auth := r.Group("/")
	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/", handlers.IndexPage)
		auth.GET("/upload", handlers.UploadPage)
		auth.GET("/files", handlers.FilesPage)
		auth.GET("/text_preview/:filename", handlers.TextPreviewPage)
		auth.GET("/logout", handlers.Logout)
		
		auth.GET("/api/files", handlers.GetFiles)
		auth.POST("/api/folder", handlers.CreateFolder)
		auth.GET("/api/storage", handlers.GetStorageInfo)
		auth.POST("/api/rename", handlers.RenameFile)
		auth.POST("/api/move", handlers.MoveFile)
		auth.POST("/api/share", handlers.ShareFile)
		auth.GET("/api/trash", handlers.GetTrash)
		auth.POST("/api/restore/:filename", handlers.RestoreFile)
		auth.GET("/preview/*filename", handlers.PreviewFile)
		auth.GET("/download/*filename", handlers.DownloadFile)
		auth.POST("/upload", handlers.UploadFile)
		auth.POST("/delete/*filename", handlers.DeleteFile)
	}
	
	r.Run(":8000")
}
