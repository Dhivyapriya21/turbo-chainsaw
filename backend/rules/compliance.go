package rules

// ComplianceFramework defines a compliance standard and its key requirements
type ComplianceFramework struct {
	Name         string
	Version      string
	Requirements []ComplianceRequirement
}

type ComplianceRequirement struct {
	ID          string
	Title       string
	Description string
	Keywords    []string // patterns that trigger this check
}

var GDPR = ComplianceFramework{
	Name:    "GDPR",
	Version: "2018",
	Requirements: []ComplianceRequirement{
		{
			ID:          "GDPR-Art25",
			Title:       "Data Protection by Design",
			Description: "Personal data must be protected by design and by default",
			Keywords:    []string{"email", "phone", "address", "ssn", "passport", "dob", "birth"},
		},
		{
			ID:          "GDPR-Art32",
			Title:       "Security of Processing",
			Description: "Appropriate technical measures to ensure data security",
			Keywords:    []string{"password", "token", "secret", "key", "credential"},
		},
		{
			ID:          "GDPR-Art17",
			Title:       "Right to Erasure",
			Description: "Data deletion mechanisms must be in place",
			Keywords:    []string{"delete", "remove", "erase", "purge"},
		},
	},
}

var PCIDSS = ComplianceFramework{
	Name:    "PCI-DSS",
	Version: "4.0",
	Requirements: []ComplianceRequirement{
		{
			ID:          "PCI-Req3",
			Title:       "Protect Stored Cardholder Data",
			Description: "Cardholder data must never be stored in plain text",
			Keywords:    []string{"card", "cvv", "pan", "credit", "debit", "expiry", "cardholder"},
		},
		{
			ID:          "PCI-Req6",
			Title:       "Develop and Maintain Secure Systems",
			Description: "All system components must be protected from known vulnerabilities",
			Keywords:    []string{"eval", "exec", "system", "shell", "cmd"},
		},
		{
			ID:          "PCI-Req8",
			Title:       "Identify and Authenticate Access",
			Description: "Unique IDs for each person with computer access",
			Keywords:    []string{"auth", "login", "session", "jwt", "token"},
		},
	},
}

var HIPAA = ComplianceFramework{
	Name:    "HIPAA",
	Version: "2013",
	Requirements: []ComplianceRequirement{
		{
			ID:          "HIPAA-164.312a",
			Title:       "Access Control",
			Description: "Technical policies to allow access only to authorized persons",
			Keywords:    []string{"patient", "medical", "health", "diagnosis", "treatment", "phi"},
		},
		{
			ID:          "HIPAA-164.312e",
			Title:       "Transmission Security",
			Description: "Guard against unauthorized access to PHI transmitted over networks",
			Keywords:    []string{"http://", "ftp://", "unencrypted", "plaintext"},
		},
	},
}

var AllFrameworks = []ComplianceFramework{GDPR, PCIDSS, HIPAA}
