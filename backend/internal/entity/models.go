package entity

import "time"

type Profile struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:200"`
	Address     string `gorm:"size:255"`
	Description string `gorm:"type:text"`
	Phone       string `gorm:"size:50"`
	Email       string `gorm:"size:120"`
	PhotoURL    string `gorm:"size:255"`
	UpdatedAt   time.Time
}

type Activity struct {
	ID        uint   `gorm:"primaryKey"`
	Title     string `gorm:"size:200"`
	Content   string `gorm:"type:text"`
	StartDate *time.Time
	EndDate   *time.Time
	CoverURL  string `gorm:"size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ActivityPhoto struct {
	ID         uint   `gorm:"primaryKey"`
	ActivityID uint   `gorm:"index"`
	FileURL    string `gorm:"size:255"`
	Caption    string `gorm:"size:255"`
}

type Document struct {
	ID        uint   `gorm:"primaryKey"`
	Title     string `gorm:"size:200"`
	FileURL   string `gorm:"size:255"`
	MimeType  string `gorm:"size:100"`
	Size      int64
	CreatedAt time.Time
}

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"uniqueIndex;size:100"`
	Password string `gorm:"size:255"` // hashed
	Role     string `gorm:"size:50"`  // "admin"
}
