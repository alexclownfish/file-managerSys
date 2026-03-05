package handlers

import (
	"file-managerSys/config"
	"file-managerSys/models"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
	"net/http"
	"time"
)

func LoginPage(c *gin.Context) {
	c.File("./static/login.html")
}

func RegisterPage(c *gin.Context) {
	c.File("./static/register.html")
}

func IndexPage(c *gin.Context) {
	c.File("./static/index.html")
}

func UploadPage(c *gin.Context) {
	c.File("./static/upload.html")
}

func FilesPage(c *gin.Context) {
	c.File("./static/files.html")
}

func TextPreviewPage(c *gin.Context) {
	c.File("./static/text_preview.html")
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"status": "error", "message": "Invalid request"})
		return
	}
	
	users, _ := models.LoadUsers(config.UsersFile)
	user, exists := users.Users[req.Username]
	
	if exists && user.Password == models.HashPassword(req.Password) {
		session := sessions.Default(c)
		session.Set("username", req.Username)
		session.Save()
		c.JSON(200, gin.H{"status": "success"})
	} else {
		c.JSON(401, gin.H{"status": "error", "message": "????????"})
	}
}

func Register(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"status": "error", "message": "Invalid request"})
		return
	}
	
	users, _ := models.LoadUsers(config.UsersFile)
	if _, exists := users.Users[req.Username]; exists {
		c.JSON(400, gin.H{"status": "error", "message": "??????"})
		return
	}
	
	users.Users[req.Username] = models.User{
		Password: models.HashPassword(req.Password),
		Role:     "user",
		Created:  time.Now().Format("2006-01-02"),
	}
	models.SaveUsers(config.UsersFile, users)
	c.JSON(200, gin.H{"status": "success"})
}

func Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}
