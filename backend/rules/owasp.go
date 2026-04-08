package rules

// OwaspRule maps an OWASP Top 10 category to its details
type OwaspRule struct {
	ID          string
	Name        string
	Description string
	CweIDs      []string
}

var OwaspTop10 = []OwaspRule{
	{
		ID:          "A01:2021",
		Name:        "Broken Access Control",
		Description: "Restrictions on authenticated users not properly enforced",
		CweIDs:      []string{"CWE-200", "CWE-201", "CWE-352"},
	},
	{
		ID:          "A02:2021",
		Name:        "Cryptographic Failures",
		Description: "Failures related to cryptography exposing sensitive data",
		CweIDs:      []string{"CWE-259", "CWE-327", "CWE-331"},
	},
	{
		ID:          "A03:2021",
		Name:        "Injection",
		Description: "SQL, NoSQL, OS, LDAP injection when untrusted data is sent as part of a command or query",
		CweIDs:      []string{"CWE-89", "CWE-77", "CWE-79"},
	},
	{
		ID:          "A04:2021",
		Name:        "Insecure Design",
		Description: "Missing or ineffective control design",
		CweIDs:      []string{"CWE-209", "CWE-256", "CWE-501"},
	},
	{
		ID:          "A05:2021",
		Name:        "Security Misconfiguration",
		Description: "Insecure default configurations, incomplete configurations, open cloud storage",
		CweIDs:      []string{"CWE-16", "CWE-611"},
	},
	{
		ID:          "A06:2021",
		Name:        "Vulnerable and Outdated Components",
		Description: "Using components with known vulnerabilities",
		CweIDs:      []string{"CWE-1104"},
	},
	{
		ID:          "A07:2021",
		Name:        "Identification and Authentication Failures",
		Description: "Weaknesses in authentication, session management",
		CweIDs:      []string{"CWE-297", "CWE-287", "CWE-384"},
	},
	{
		ID:          "A08:2021",
		Name:        "Software and Data Integrity Failures",
		Description: "Code and infrastructure without integrity verification",
		CweIDs:      []string{"CWE-829", "CWE-494"},
	},
	{
		ID:          "A09:2021",
		Name:        "Security Logging and Monitoring Failures",
		Description: "Insufficient logging, monitoring, and alerting",
		CweIDs:      []string{"CWE-778", "CWE-223"},
	},
	{
		ID:          "A10:2021",
		Name:        "Server-Side Request Forgery",
		Description: "SSRF flaws when fetching remote resources without validating user-supplied URL",
		CweIDs:      []string{"CWE-918"},
	},
}

// GetOwaspByID returns an OWASP rule by its ID
func GetOwaspByID(id string) *OwaspRule {
	for i := range OwaspTop10 {
		if OwaspTop10[i].ID == id {
			return &OwaspTop10[i]
		}
	}
	return nil
}
