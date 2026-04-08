package models

import "time"

type ScanStatus string

const (
	StatusPending ScanStatus = "pending"
	StatusRunning ScanStatus = "running"
	StatusDone    ScanStatus = "done"
	StatusFailed  ScanStatus = "failed"
)

type Scan struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Status    ScanStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Target    string     `gorm:"type:text;not null" json:"target"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Findings  []Finding  `gorm:"foreignKey:ScanID" json:"findings,omitempty"`
	Report    *Report    `gorm:"foreignKey:ScanID" json:"report,omitempty"`
}
