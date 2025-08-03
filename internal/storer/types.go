package storer

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex"`
	Password string
	Email    string `gorm:"uniqueIndex"`
	Projects []Project
}

type Project struct {
	gorm.Model
	Name        string
	Description string
	Deadline    string
	UserID      uint
	User        User
	Commits     []Commit
}

type Commit struct {
	gorm.Model
	ProjectID uint
	Message   string
	Rating    int
	Date      string
}
