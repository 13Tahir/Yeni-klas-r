package handlers

import (
	"golearn/database"
	"golearn/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProgressInput struct {
	CourseID    uint `json:"course_id" binding:"required"`
	LessonID    uint `json:"lesson_id" binding:"required"`
	IsCompleted bool `json:"is_completed"`
}

func UpdateProgress(c *gin.Context) {
	var input ProgressInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	studentID, _ := c.Get("user_id")

	var progress models.Progress
	err := database.DB.Where("user_id = ? AND lesson_id = ?", studentID.(uint), input.LessonID).First(&progress).Error
	
	if err != nil {
		// New Progress Record
		progress = models.Progress{
			UserID:      studentID.(uint),
			CourseID:    input.CourseID,
			LessonID:    input.LessonID,
			IsCompleted: input.IsCompleted,
		}
		if err := database.DB.Create(&progress).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save progress"})
			return
		}
	} else {
		// Update existing progress record
		progress.IsCompleted = input.IsCompleted
		if err := database.DB.Save(&progress).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update progress"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Progress updated successfully", "progress": progress})
}

func GetStudentProgress(c *gin.Context) {
	courseIDParam := c.Param("course_id")
	courseID, err := strconv.Atoi(courseIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	studentID, _ := c.Get("user_id")

	var progresses []models.Progress
	if err := database.DB.Where("user_id = ? AND course_id = ?", studentID.(uint), courseID).Find(&progresses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch progress"})
		return
	}

	// Dynamic calculation for completion percentage
	var totalLessons int64
	database.DB.Model(&models.Lesson{}).Where("course_id = ?", courseID).Count(&totalLessons)

	if totalLessons == 0 {
		c.JSON(http.StatusOK, gin.H{
			"progresses": progresses, 
			"completion_percentage": 0,
		})
		return
	}

	completedCount := 0
	for _, p := range progresses {
		if p.IsCompleted {
			completedCount++
		}
	}

	percentage := (completedCount * 100) / int(totalLessons)

	c.JSON(http.StatusOK, gin.H{
		"progresses":            progresses,
		"completion_percentage": percentage,
	})
}
