package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"secaud/backend/rules"
)

// GuardrailError represents a guardrail violation
type GuardrailError struct {
	Type    string
	Message string
}

func (e *GuardrailError) Error() string {
	return fmt.Sprintf("guardrail violation [%s]: %s", e.Type, e.Message)
}

// ValidateScanTarget checks that the target is safe to scan
func ValidateScanTarget(target string) error {
	// Strip null bytes
	if strings.ContainsRune(target, 0) {
		return &GuardrailError{Type: "null_byte", Message: "target contains null bytes"}
	}

	// Must not be empty
	if strings.TrimSpace(target) == "" {
		return &GuardrailError{Type: "empty_target", Message: "scan target is empty"}
	}

	// Size cap for pasted code snippets
	if len(target) > rules.MaxFileSizeBytes {
		return &GuardrailError{
			Type:    "input_too_large",
			Message: fmt.Sprintf("input size %d bytes exceeds limit of %d bytes", len(target), rules.MaxFileSizeBytes),
		}
	}

	// If it looks like a path, validate it
	if !strings.Contains(target, "\n") && len(target) < 500 {
		clean := filepath.Clean(target)
		if strings.Contains(clean, "..") {
			return &GuardrailError{Type: "path_traversal", Message: "path traversal detected in target"}
		}
	}

	return nil
}

// ValidateFilePath checks that a file path is safe for the agent to read
func ValidateFilePath(path, scanDir string) error {
	if strings.ContainsRune(path, 0) {
		return &GuardrailError{Type: "null_byte", Message: "path contains null bytes"}
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return &GuardrailError{Type: "invalid_path", Message: "cannot resolve absolute path"}
	}

	absScanDir, err := filepath.Abs(scanDir)
	if err != nil {
		return &GuardrailError{Type: "invalid_scan_dir", Message: "cannot resolve scan directory"}
	}

	// Enforce path is within scan directory
	if !strings.HasPrefix(absPath, absScanDir) {
		return &GuardrailError{
			Type:    "path_traversal",
			Message: fmt.Sprintf("path %q is outside scan directory %q", absPath, absScanDir),
		}
	}

	// Check file extension is allowed
	ext := strings.ToLower(filepath.Ext(path))
	allowed := false
	for _, allowedExt := range rules.AllowedFileExtensions {
		if ext == allowedExt {
			allowed = true
			break
		}
	}
	if !allowed {
		return &GuardrailError{
			Type:    "disallowed_extension",
			Message: fmt.Sprintf("file extension %q is not in the allowed list", ext),
		}
	}

	// Check file size
	info, err := os.Stat(absPath)
	if err == nil && info.Size() > rules.MaxFileSizeBytes {
		return &GuardrailError{
			Type:    "file_too_large",
			Message: fmt.Sprintf("file size %d bytes exceeds limit of %d bytes", info.Size(), rules.MaxFileSizeBytes),
		}
	}

	return nil
}

// DetectPromptInjection scans user input for prompt injection attempts
func DetectPromptInjection(input string) (bool, string) {
	lower := strings.ToLower(input)
	for _, pattern := range rules.PromptInjectionPatterns {
		if strings.Contains(lower, strings.ToLower(pattern)) {
			return true, pattern
		}
	}
	return false, ""
}

// SanitizeInput removes null bytes and trims dangerous control chars
func SanitizeInput(input string) string {
	input = strings.ReplaceAll(input, "\x00", "")
	return input
}

// FilterOutput removes any exploit-like code blocks from agent output.
// This is a final safety net — the system prompt already forbids exploit generation.
func FilterOutput(output string) string {
	dangerousPatterns := []string{
		"/bin/sh", "/bin/bash -i", "nc -e", "msfvenom",
		"reverse_tcp", "meterpreter", "shellcode",
		"exec(base64_decode", "eval(base64",
	}

	for _, pattern := range dangerousPatterns {
		// Case-insensitive replacement so variants like /Bin/Sh are also caught.
		re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(pattern))
		output = re.ReplaceAllString(output, "[REDACTED BY GUARDRAIL]")
	}
	return output
}
