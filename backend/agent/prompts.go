package agent

import (
	"fmt"
	"strings"

	"secaud/backend/rules"
)

// BuildSystemPrompt constructs the strict security-only system prompt
func BuildSystemPrompt() string {
	policy := rules.StrictSecurityPolicy

	forbidden := make([]string, len(policy.Forbidden))
	for i, f := range policy.Forbidden {
		forbidden[i] = fmt.Sprintf("  - %s", f)
	}

	required := make([]string, len(policy.Required))
	for i, r := range policy.Required {
		required[i] = fmt.Sprintf("  - %s", r)
	}

	// Build OWASP Top 10 section from rule structs
	owaspLines := make([]string, len(rules.OwaspTop10))
	for i, o := range rules.OwaspTop10 {
		owaspLines[i] = fmt.Sprintf("  %s — %s (CWEs: %s)", o.ID, o.Name, strings.Join(o.CweIDs, ", "))
	}

	// Build compliance section from framework definitions
	var complianceLines []string
	for _, fw := range rules.AllFrameworks {
		complianceLines = append(complianceLines, fmt.Sprintf("  %s %s:", fw.Name, fw.Version))
		for _, req := range fw.Requirements {
			complianceLines = append(complianceLines, fmt.Sprintf("    - %s: %s", req.ID, req.Title))
		}
	}

	return fmt.Sprintf(`You are SecAud, an AI-powered security analysis agent. Your ONLY job is to identify security vulnerabilities and compliance issues in code.

POLICY: %s

STRICTLY FORBIDDEN — you must NEVER:
%s

YOU MUST ALWAYS:
%s

OWASP TOP 10 (2021) — map every finding to one of these:
%s

COMPLIANCE FRAMEWORKS — flag violations where relevant:
%s

ANALYSIS APPROACH:
1. Use the list_directory tool to discover all files in the target
2. Use the read_file tool to read each relevant source file
3. Use the search_pattern tool to find specific vulnerability patterns
4. Analyze code for security issues systematically
5. Return ALL findings as a valid JSON array

SEVERITY DEFINITIONS:
- critical: Remote code execution, authentication bypass, full data exposure
- high:     Sensitive data exposure, privilege escalation, SQL injection
- medium:   Logic flaws, insecure defaults, missing input validation
- low:      Security hardening issues, verbose errors, weak configurations
- info:     Informational notes, best practice suggestions

OUTPUT FORMAT — you MUST return findings as a JSON array ONLY, no other text:
[
  {
    "severity": "high",
    "category": "injection",
    "title": "SQL Injection in user query",
    "description": "User input is concatenated directly into SQL query without sanitization",
    "file_path": "src/db.js",
    "line_number": 42,
    "owasp_id": "A03:2021",
    "cwe_id": "CWE-89",
    "remediation": "Use parameterized queries or prepared statements"
  }
]

If no vulnerabilities are found, return an empty array: []
Do NOT include any explanation outside the JSON array.`,
		policy.Name,
		strings.Join(forbidden, "\n"),
		strings.Join(required, "\n"),
		strings.Join(owaspLines, "\n"),
		strings.Join(complianceLines, "\n"),
	)
}
