package models

import "time"

type Report struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ScanID        uint      `gorm:"uniqueIndex;not null" json:"scan_id"`
	Summary       string    `gorm:"type:text" json:"summary"`
	TotalCritical int       `json:"total_critical"`
	TotalHigh     int       `json:"total_high"`
	TotalMedium   int       `json:"total_medium"`
	TotalLow      int       `json:"total_low"`
	TotalInfo     int       `json:"total_info"`
	CreatedAt     time.Time `json:"created_at"`
}
