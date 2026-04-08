package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"secaud/backend/rules"
)

// ToolDefinitions returns the tools Claude is allowed to call
func ToolDefinitions() []anthropic.ToolUnionParam {
	params := []anthropic.ToolParam{
		{
			Name:        "read_file",
			Description: anthropic.String("Read the contents of a source code file. Only allowed within the scan directory."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "Absolute or relative path to the file to read",
					},
				},
				Required: []string{"path"},
			},
		},
		{
			Name:        "list_directory",
			Description: anthropic.String("List files in a directory, filtered by allowed code extensions."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "Directory path to list",
					},
					"recursive": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to list files recursively",
					},
				},
				Required: []string{"path"},
			},
		},
		{
			Name:        "search_pattern",
			Description: anthropic.String("Search for a regex pattern in a file and return matching lines with line numbers."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "File path to search in",
					},
					"pattern": map[string]interface{}{
						"type":        "string",
						"description": "Regular expression pattern to search for",
					},
				},
				Required: []string{"path", "pattern"},
			},
		},
	}
	result := make([]anthropic.ToolUnionParam, len(params))
	for i := range params {
		result[i] = anthropic.ToolUnionParam{OfTool: &params[i]}
	}
	return result
}

// ExecuteTool dispatches a tool call from Claude and returns the result
func ExecuteTool(name string, inputJSON json.RawMessage, scanDir string) string {
	switch name {
	case "read_file":
		return execReadFile(inputJSON, scanDir)
	case "list_directory":
		return execListDirectory(inputJSON, scanDir)
	case "search_pattern":
		return execSearchPattern(inputJSON, scanDir)
	default:
		return fmt.Sprintf(`{"error": "unknown tool: %s"}`, name)
	}
}

func execReadFile(inputJSON json.RawMessage, scanDir string) string {
	var input struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(inputJSON, &input); err != nil {
		return `{"error": "invalid input"}`
	}

	if err := ValidateFilePath(input.Path, scanDir); err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}

	content, err := os.ReadFile(input.Path)
	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}

	return string(content)
}

func execListDirectory(inputJSON json.RawMessage, scanDir string) string {
	var input struct {
		Path      string `json:"path"`
		Recursive bool   `json:"recursive"`
	}
	if err := json.Unmarshal(inputJSON, &input); err != nil {
		return `{"error": "invalid input"}`
	}

	// Validate the directory is within scan dir
	absPath, err := filepath.Abs(input.Path)
	if err != nil {
		return `{"error": "cannot resolve path"}`
	}
	absScanDir, _ := filepath.Abs(scanDir)
	if !strings.HasPrefix(absPath, absScanDir) {
		return `{"error": "path is outside scan directory"}`
	}

	var files []string

	if input.Recursive {
		err = filepath.Walk(absPath, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			if isAllowedExt(p) {
				files = append(files, p)
			}
			return nil
		})
	} else {
		entries, err2 := os.ReadDir(absPath)
		if err2 != nil {
			return fmt.Sprintf(`{"error": %q}`, err2.Error())
		}
		for _, e := range entries {
			if !e.IsDir() && isAllowedExt(e.Name()) {
				files = append(files, filepath.Join(absPath, e.Name()))
			}
		}
	}

	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}

	result, _ := json.Marshal(map[string]interface{}{"files": files})
	return string(result)
}

func execSearchPattern(inputJSON json.RawMessage, scanDir string) string {
	var input struct {
		Path    string `json:"path"`
		Pattern string `json:"pattern"`
	}
	if err := json.Unmarshal(inputJSON, &input); err != nil {
		return `{"error": "invalid input"}`
	}

	if err := ValidateFilePath(input.Path, scanDir); err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}

	re, err := regexp.Compile(input.Pattern)
	if err != nil {
		return fmt.Sprintf(`{"error": "invalid regex: %s"}`, err.Error())
	}

	content, err := os.ReadFile(input.Path)
	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}

	type Match struct {
		Line    int    `json:"line"`
		Content string `json:"content"`
	}

	var matches []Match
	for i, line := range strings.Split(string(content), "\n") {
		if re.MatchString(line) {
			matches = append(matches, Match{Line: i + 1, Content: strings.TrimSpace(line)})
		}
	}

	result, _ := json.Marshal(map[string]interface{}{"matches": matches, "count": len(matches)})
	return string(result)
}

func isAllowedExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, a := range rules.AllowedFileExtensions {
		if ext == a {
			return true
		}
	}
	return false
}
