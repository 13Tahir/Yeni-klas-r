package models

import "gorm.io/gorm"

type Quiz struct {
	gorm.Model
	CourseID    uint       `gorm:"not null" json:"course_id"`
	Title       string     `gorm:"size:255;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	
	Questions   []Question `gorm:"constraint:OnDelete:CASCADE;" json:"questions,omitempty"`
}

type Question struct {
	gorm.Model
	QuizID        uint   `gorm:"not null" json:"quiz_id"`
	Text          string `gorm:"type:text;not null" json:"text"`
	OptionA       string `gorm:"size:255;not null" json:"option_a"`
	OptionB       string `gorm:"size:255;not null" json:"option_b"`
	OptionC       string `gorm:"size:255;not null" json:"option_c"`
	OptionD       string `gorm:"size:255;not null" json:"option_d"`
	CorrectOption string `gorm:"size:1;not null" json:"correct_option"` // A, B, C, D
}

type QuizResult struct {
	gorm.Model
	UserID uint `gorm:"not null" json:"user_id"`
	QuizID uint `gorm:"not null" json:"quiz_id"`
	Score  int  `gorm:"not null;default:0" json:"score"`
}
