package handlers

import (
	"golearn/database"
	"golearn/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// -- Quiz Handlers --

type QuizInput struct {
	CourseID    uint   `json:"course_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func CreateQuiz(c *gin.Context) {
	var input QuizInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	var course models.Course
	if err := database.DB.First(&course, input.CourseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	teacherID, _ := c.Get("user_id")
	if course.TeacherID != teacherID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to add quizzes to this course"})
		return
	}

	quiz := models.Quiz{
		CourseID:    input.CourseID,
		Title:       input.Title,
		Description: input.Description,
	}

	if err := database.DB.Create(&quiz).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create quiz"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Quiz created successfully", "quiz": quiz})
}

// -- Question Handlers --

type QuestionInput struct {
	QuizID        uint   `json:"quiz_id" binding:"required"`
	Text          string `json:"text" binding:"required"`
	OptionA       string `json:"option_a" binding:"required"`
	OptionB       string `json:"option_b" binding:"required"`
	OptionC       string `json:"option_c" binding:"required"`
	OptionD       string `json:"option_d" binding:"required"`
	CorrectOption string `json:"correct_option" binding:"required"` // A, B, C, or D
}

func AddQuestion(c *gin.Context) {
	var input QuestionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Validate correct_option
	validOption := strings.ToUpper(input.CorrectOption)
	if validOption != "A" && validOption != "B" && validOption != "C" && validOption != "D" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "correct_option must be A, B, C, or D"})
		return
	}

	var quiz models.Quiz
	if err := database.DB.First(&quiz, input.QuizID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	// Check permissions 
	var course models.Course
	database.DB.First(&course, quiz.CourseID)
	teacherID, _ := c.Get("user_id")
	if course.TeacherID != teacherID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	question := models.Question{
		QuizID:        input.QuizID,
		Text:          input.Text,
		OptionA:       input.OptionA,
		OptionB:       input.OptionB,
		OptionC:       input.OptionC,
		OptionD:       input.OptionD,
		CorrectOption: validOption,
	}

	if err := database.DB.Create(&question).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add question"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Question added successfully", "question": question})
}

func GetQuiz(c *gin.Context) {
	idParam := c.Param("id")
	quizID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	var quiz models.Quiz
	// Load all related questions
	if err := database.DB.Preload("Questions").First(&quiz, quizID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	c.JSON(http.StatusOK, quiz)
}

// -- Quiz Submission Handlers --

type QuizSubmission struct {
	Answers map[uint]string `json:"answers" binding:"required"` // Example: {"1": "A", "2": "C"}
}

func SubmitQuiz(c *gin.Context) {
	idParam := c.Param("id")
	quizID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	var submission QuizSubmission
	if err := c.ShouldBindJSON(&submission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	var quiz models.Quiz
	if err := database.DB.Preload("Questions").First(&quiz, quizID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	studentID, _ := c.Get("user_id")

	// Grade the quiz
	score := 0
	totalQuestions := len(quiz.Questions)
	if totalQuestions == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Quiz has no questions to grade"})
		return
	}

	for _, question := range quiz.Questions {
		studentAns, exists := submission.Answers[question.ID]
		// Safe comparisions
		if exists && strings.ToUpper(studentAns) == question.CorrectOption {
			score++
		}
	}

	percentage := (score * 100) / totalQuestions

	// Keep record of result
	result := models.QuizResult{
		UserID: studentID.(uint),
		QuizID: quiz.ID,
		Score:  percentage,
	}

	if err := database.DB.Create(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save quiz result"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Quiz submitted successfully",
		"score":   result.Score,
		"correct": score,
		"total":   totalQuestions,
	})
}
