package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go-batch/internal/processor"
	"go-batch/internal/storage"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, uploader storage.FileUploader) *gin.Engine {
	r := gin.Default()
	r.StaticFile("/", "./public/index.html")
	r.POST("/upload", func(c *gin.Context) {
		UploadCSV(c, db, uploader)
	})
	return r
}

func UploadCSV(c *gin.Context, db *gorm.DB, uploader storage.FileUploader) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
		return
	}

	fileName := fmt.Sprintf("upload_%d_%s", time.Now().Unix(), header.Filename)
	err = uploader.UploadFile(c.Request.Context(), fileName, bytes.NewReader(content))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload to bucket", "details": err.Error()})
		return
	}

	err = processor.ParseAndSave(db, bytes.NewReader(content))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse and save CSV", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded and parsing started",
		"fileKey": fileName,
	})
}
