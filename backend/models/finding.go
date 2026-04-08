package models

type Severity string
type Category string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

const (
	CategoryInjection        Category = "injection"
	CategoryAuth             Category = "auth"
	CategoryExposure         Category = "exposure"
	CategoryMisconfiguration Category = "misconfiguration"
	CategoryAccessControl    Category = "access_control"
	CategoryCrypto           Category = "crypto"
	CategoryComponents       Category = "components"
	CategoryLogging          Category = "logging"
)

type Finding struct {
	ID          uint     `gorm:"primaryKey;autoIncrement" json:"id"`
	ScanID      uint     `gorm:"not null;index" json:"scan_id"`
	Severity    Severity `gorm:"type:varchar(20)" json:"severity"`
	Category    Category `gorm:"type:varchar(50)" json:"category"`
	Title       string   `gorm:"type:varchar(255)" json:"title"`
	Description string   `gorm:"type:text" json:"description"`
	FilePath    string   `gorm:"type:varchar(500)" json:"file_path"`
	LineNumber  int      `json:"line_number"`
	OwaspID     string   `gorm:"type:varchar(50)" json:"owasp_id"`
	CweID       string   `gorm:"type:varchar(50)" json:"cwe_id"`
	Remediation string   `gorm:"type:text" json:"remediation"`
}
