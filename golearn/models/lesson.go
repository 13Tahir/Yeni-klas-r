package models

import "gorm.io/gorm"

type Lesson struct {
	gorm.Model
	CourseID uint   `gorm:"not null" json:"course_id"`
	Title    string `gorm:"size:255;not null" json:"title"`
	Content  string `gorm:"type:text;not null" json:"content"`
	VideoURL string `gorm:"size:255" json:"video_url"`
	Order    int    `gorm:"not null;default:0" json:"order"`
}
