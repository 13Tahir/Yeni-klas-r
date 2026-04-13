package main

import (
	"log"

	"golearn/database"
	_ "golearn/docs" // Swagger belgelerini içeri aktarmak için zorunlu
	"golearn/handlers"
	"golearn/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title GoLearn - Uzaktan Eğitim Platformu REST API
// @version 1.0
// @description GoLearn için yapılmış production-ready API dökümantasyonu.
// @termsOfService http://swagger.io/terms/

// @contact.name Eğitim Destek
// @contact.url http://www.golearn.io/support
// @contact.email support@golearn.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// 1. Veritabanı Başlat ve Tabloları Senkronize Et (AutoMigrate)
	database.InitDB()

	// 2. Gin Router oluştur
	r := gin.Default()

	// 3. Global Middleware'ler: Rate Limiting
	r.Use(middleware.RateLimit())

	// 4. Swagger Ucu
	// Swagger paneline ulaşmak için: GET http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 5. API Rotaları (Routes)
	api := r.Group("/api/v1")
	{
		// Auth Rotaları
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		// Korumalı Rotalar (Sadece Login Olanlar)
		protected := api.Group("/")
		protected.Use(middleware.AuthRequired())
		{
			// WebSocket bağlantı ucu
			protected.GET("/ws", handlers.WsHandler)

			// Progress Rotaları (Öğrenci)
			protected.POST("/progress", handlers.UpdateProgress)
			protected.GET("/progress/:course_id", handlers.GetStudentProgress)

			// Quiz Çözme Rotaları (Öğrenci)
			protected.GET("/quiz/:id", handlers.GetQuiz)
			protected.POST("/quiz/:id/submit", handlers.SubmitQuiz)

			// Herkesin okuyabildiği, ama sadece öğretmenin yazabildiği Course/Lesson Rotaları
			course := protected.Group("/courses")
			{
				course.GET("", handlers.GetCourses)
				course.GET("/:id", handlers.GetCourse)

				// Eğitmen (Teacher) Rolüne Özel Alt Rotalar
				teacherGroup := course.Group("/")
				teacherGroup.Use(middleware.TeacherOnly())
				{
					// Kurs Ekleme / Güncelleme / Silme
					teacherGroup.POST("", handlers.CreateCourse)
					teacherGroup.PUT("/:id", handlers.UpdateCourse)
					teacherGroup.DELETE("/:id", handlers.DeleteCourse)

					// Ders (Lesson) İşlemleri
					teacherGroup.POST("/lesson", handlers.CreateLesson)
					teacherGroup.PUT("/lesson/:id", handlers.UpdateLesson)
					teacherGroup.DELETE("/lesson/:id", handlers.DeleteLesson)

					// Ders-İçi Quiz İşlemleri
					teacherGroup.POST("/quiz", handlers.CreateQuiz)
					teacherGroup.POST("/quiz/question", handlers.AddQuestion)
				}
			}
		}
	}

	log.Println("GoLearn Server is successfully starting on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
