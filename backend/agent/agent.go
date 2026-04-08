package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"secaud/backend/models"
)

// RawFinding is the JSON structure Claude returns for each finding
type RawFinding struct {
	Severity    string `json:"severity"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	FilePath    string `json:"file_path"`
	LineNumber  int    `json:"line_number"`
	OwaspID     string `json:"owasp_id"`
	CweID       string `json:"cwe_id"`
	Remediation string `json:"remediation"`
}

// RunScan runs the full security analysis agent for a given target
// target can be a file path, directory path, or raw code snippet
// scanDir is the directory the agent is allowed to read from
func RunScan(ctx context.Context, target, scanDir string) ([]models.Finding, string, error) {
	// Guardrail: validate input
	if err := ValidateScanTarget(target); err != nil {
		return nil, "", fmt.Errorf("input validation failed: %w", err)
	}

	// Guardrail: detect prompt injection in submitted code
	if injected, pattern := DetectPromptInjection(target); injected {
		logAudit("PROMPT_INJECTION_DETECTED", fmt.Sprintf("pattern: %q", pattern))
		target = SanitizeInput(target)
	}

	client := anthropic.NewClient() // reads ANTHROPIC_API_KEY from env

	systemPrompt := BuildSystemPrompt()
	userMessage := fmt.Sprintf(
		"Please perform a full security analysis of the following target.\n\nTarget: %s\nScan directory: %s\n\nAnalyze all files and return findings as JSON.",
		target, scanDir,
	)

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)),
	}

	tools := ToolDefinitions()
	logAudit("SCAN_START", fmt.Sprintf("target=%s", target))

	// Tool loop — keep calling until end_turn
	for {
		stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeOpus4_6,
			MaxTokens: 16000,
			Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}},
			System: []anthropic.TextBlockParam{
				{Text: systemPrompt},
			},
			Tools:    tools,
			Messages: messages,
		})

		// Accumulate the full response from the stream
		var resp anthropic.Message
		for stream.Next() {
			if err := resp.Accumulate(stream.Current()); err != nil {
				stream.Close()
				return nil, "", fmt.Errorf("stream accumulate error: %w", err)
			}
		}
		if err := stream.Err(); err != nil {
			stream.Close()
			return nil, "", fmt.Errorf("claude stream error: %w", err)
		}
		stream.Close()

		// Append assistant response to history
		messages = append(messages, resp.ToParam())

		if resp.StopReason == anthropic.StopReasonEndTurn {
			var output string
			for _, block := range resp.Content {
				if block.Type == "text" {
					output += block.Text
				}
			}

			output = FilterOutput(output)
			logAudit("SCAN_COMPLETE", fmt.Sprintf("output_len=%d", len(output)))

			findings, summary, err := parseFindings(output)
			if err != nil {
				return nil, "", fmt.Errorf("failed to parse findings: %w", err)
			}
			return findings, summary, nil
		}

		if resp.StopReason != anthropic.StopReasonToolUse {
			break
		}

		// Execute tool calls
		var toolResults []anthropic.ContentBlockParamUnion
		for _, block := range resp.Content {
			if block.Type == "tool_use" {
				logAudit("TOOL_CALL", fmt.Sprintf("tool=%s", block.Name))

				result := ExecuteTool(block.Name, json.RawMessage(block.JSON.Input.Raw()), scanDir)
				toolResults = append(toolResults, anthropic.NewToolResultBlock(block.ID, result, false))
			}
		}

		if len(toolResults) > 0 {
			messages = append(messages, anthropic.NewUserMessage(toolResults...))
		}
	}

	return nil, "", fmt.Errorf("agent loop ended unexpectedly")
}

// parseFindings extracts the JSON findings array from Claude's output
func parseFindings(output string) ([]models.Finding, string, error) {
	// Find JSON array in output
	start := strings.Index(output, "[")
	end := strings.LastIndex(output, "]")
	if start == -1 || end == -1 || end <= start {
		// No findings
		return []models.Finding{}, "No vulnerabilities found.", nil
	}

	jsonStr := output[start : end+1]
	var raw []RawFinding
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, "", fmt.Errorf("JSON parse error: %w (output: %s)", err, jsonStr[:min(200, len(jsonStr))])
	}

	findings := make([]models.Finding, len(raw))
	for i, r := range raw {
		findings[i] = models.Finding{
			Severity:    models.Severity(r.Severity),
			Category:    models.Category(r.Category),
			Title:       r.Title,
			Description: r.Description,
			FilePath:    r.FilePath,
			LineNumber:  r.LineNumber,
			OwaspID:     r.OwaspID,
			CweID:       r.CweID,
			Remediation: r.Remediation,
		}
	}

	summary := buildSummary(findings)
	return findings, summary, nil
}

func buildSummary(findings []models.Finding) string {
	counts := map[models.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}
	return fmt.Sprintf(
		"Scan complete. Found %d total issues: %d critical, %d high, %d medium, %d low, %d info.",
		len(findings),
		counts[models.SeverityCritical],
		counts[models.SeverityHigh],
		counts[models.SeverityMedium],
		counts[models.SeverityLow],
		counts[models.SeverityInfo],
	)
}

// auditLogPath returns an absolute path for audit.log.
// Respects AUDIT_LOG_PATH env var; falls back to the directory of the running executable.
func auditLogPath() string {
	if p := os.Getenv("AUDIT_LOG_PATH"); p != "" {
		return p
	}
	exe, err := os.Executable()
	if err != nil {
		return "audit.log"
	}
	return filepath.Join(filepath.Dir(exe), "audit.log")
}

func logAudit(event, detail string) {
	f, err := os.OpenFile(auditLogPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("audit log error: %v", err)
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[%s] %s | %s\n", time.Now().Format(time.RFC3339), event, detail)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
