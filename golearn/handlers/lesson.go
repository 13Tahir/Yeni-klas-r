package handlers

import (
	"golearn/database"
	"golearn/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LessonInput struct {
	CourseID uint   `json:"course_id" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	VideoURL string `json:"video_url"`
	Order    int    `json:"order"`
}

func CreateLesson(c *gin.Context) {
	var input LessonInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Verify the course exists and the current user is the teacher
	var course models.Course
	if err := database.DB.First(&course, input.CourseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	teacherID, exists := c.Get("user_id")
	if !exists || course.TeacherID != teacherID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to add lessons to this course"})
		return
	}

	lesson := models.Lesson{
		CourseID: input.CourseID,
		Title:    input.Title,
		Content:  input.Content,
		VideoURL: input.VideoURL,
		Order:    input.Order,
	}

	if err := database.DB.Create(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create lesson"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Lesson created successfully", "lesson": lesson})
}

func GetLesson(c *gin.Context) {
	idParam := c.Param("id")
	lessonID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	var lesson models.Lesson
	if err := database.DB.First(&lesson, lessonID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	c.JSON(http.StatusOK, lesson)
}

func UpdateLesson(c *gin.Context) {
	idParam := c.Param("id")
	lessonID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	var lesson models.Lesson
	if err := database.DB.First(&lesson, lessonID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	// Fetch linked course to verify permission
	var course models.Course
	if err := database.DB.First(&course, lesson.CourseID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Course linked to this lesson not found"})
		return
	}

	teacherID, _ := c.Get("user_id")
	if course.TeacherID != teacherID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to update this lesson"})
		return
	}

	type LessUpdateInput struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		VideoURL string `json:"video_url"`
		Order    int    `json:"order"`
	}

	var input LessUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Update fields if provided
	if input.Title != "" { lesson.Title = input.Title }
	if input.Content != "" { lesson.Content = input.Content }
	if input.VideoURL != "" { lesson.VideoURL = input.VideoURL }
	if input.Order != 0 { lesson.Order = input.Order }

	if err := database.DB.Save(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson updated successfully", "lesson": lesson})
}

func DeleteLesson(c *gin.Context) {
	idParam := c.Param("id")
	lessonID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	var lesson models.Lesson
	if err := database.DB.First(&lesson, lessonID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	// Check teacher authorization again
	var course models.Course
	database.DB.First(&course, lesson.CourseID)
	
	teacherID, _ := c.Get("user_id")
	if course.TeacherID != teacherID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to delete this lesson"})
		return
	}

	if err := database.DB.Delete(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson deleted successfully"})
}
