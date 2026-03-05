package handlers

import (
	"file-managerSys/config"
	"github.com/gin-gonic/gin"
	"os"
	"path/filepath"
)

func GetFiles(c *gin.Context) {
	subPath := c.Query("path")
	if subPath == "" {
		subPath = "."
	}
	fullPath := filepath.Join(config.UploadDir, subPath)
	files, _ := os.ReadDir(fullPath)
	var result []gin.H
	for _, f := range files {
		if f.Name() == ".trash" {
			continue
		}
		info, _ := f.Info()
		result = append(result, gin.H{
			"name":   f.Name(),
			"size":   info.Size(),
			"mtime":  info.ModTime().Unix(),
			"isDir":  f.IsDir(),
		})
	}
	c.JSON(200, result)
}

func CreateFolder(c *gin.Context) {
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	c.BindJSON(&req)
	fullPath := filepath.Join(config.UploadDir, req.Path, req.Name)
	os.MkdirAll(fullPath, 0755)
	c.JSON(200, gin.H{"status": "success"})
}
func UploadFile(c *gin.Context) {
	subPath := c.PostForm("path")
	file, _ := c.FormFile("file")
	dst := filepath.Join(config.UploadDir, subPath, file.Filename)
	c.SaveUploadedFile(file, dst)
	c.JSON(200, gin.H{"status": "success"})
}

func PreviewFile(c *gin.Context) {
	filename := c.Param("filename")
	path := filepath.Join(config.UploadDir, filename)
	c.Header("Content-Disposition", "inline")
	c.File(path)
}

func DownloadFile(c *gin.Context) {
	filename := c.Param("filename")
	path := filepath.Join(config.UploadDir, filename)
	c.Header("Content-Disposition", "attachment; filename="+filepath.Base(filename))
	c.File(path)
}

func DeleteFile(c *gin.Context) {
	filename := c.Param("filename")
	path := filepath.Join(config.UploadDir, filename)
	trashPath := filepath.Join(config.UploadDir, ".trash", filename)
	os.MkdirAll(filepath.Dir(trashPath), 0755)
	os.Rename(path, trashPath)
	c.JSON(200, gin.H{"status": "success"})
}

func GetStorageInfo(c *gin.Context) {
	var totalSize int64
	filepath.Walk(config.UploadDir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})
	c.JSON(200, gin.H{"used": totalSize, "total": int64(10 * 1024 * 1024 * 1024)})
}
func RenameFile(c *gin.Context) {
	var req struct {
		OldPath string `json:"oldPath"`
		NewName string `json:"newName"`
	}
	c.BindJSON(&req)
	oldPath := filepath.Join(config.UploadDir, req.OldPath)
	newPath := filepath.Join(filepath.Dir(oldPath), req.NewName)
	os.Rename(oldPath, newPath)
	c.JSON(200, gin.H{"status": "success"})
}

func MoveFile(c *gin.Context) {
	var req struct {
		Source string `json:"source"`
		Target string `json:"target"`
	}
	c.BindJSON(&req)
	srcPath := filepath.Join(config.UploadDir, req.Source)
	dstPath := filepath.Join(config.UploadDir, req.Target, filepath.Base(req.Source))
	os.Rename(srcPath, dstPath)
	c.JSON(200, gin.H{"status": "success"})
}

func GetTrash(c *gin.Context) {
	trashPath := filepath.Join(config.UploadDir, ".trash")
	files, _ := os.ReadDir(trashPath)
	var result []gin.H
	for _, f := range files {
		info, _ := f.Info()
		result = append(result, gin.H{"name": f.Name(), "size": info.Size(), "mtime": info.ModTime().Unix()})
	}
	c.JSON(200, result)
}

func RestoreFile(c *gin.Context) {
	filename := c.Param("filename")
	trashPath := filepath.Join(config.UploadDir, ".trash", filename)
	restorePath := filepath.Join(config.UploadDir, filename)
	os.Rename(trashPath, restorePath)
	c.JSON(200, gin.H{"status": "success"})
}
