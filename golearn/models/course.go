package models

import "gorm.io/gorm"

type Course struct {
	gorm.Model
	Title       string `gorm:"size:255;not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	TeacherID   uint   `gorm:"not null" json:"teacher_id"`
	IsPublished bool   `gorm:"default:false" json:"is_published"`

	Lessons  []Lesson `gorm:"constraint:OnDelete:CASCADE;" json:"lessons,omitempty"`
	Quizzes  []Quiz   `gorm:"constraint:OnDelete:CASCADE;" json:"quizzes,omitempty"`
}
