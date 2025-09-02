package config

import (
	"fmt"
	"strings"
)

// ToolName represents a tool identifier
type ToolName string

// Available tool names - these match the tool names used in registration
const (
	ToolGoToDefinition      ToolName = "GoToDefinition"
	ToolFindReferences      ToolName = "FindReferences"
	ToolGetDiagnostics      ToolName = "GetDiagnostics"
	ToolHover               ToolName = "Hover"
	ToolRenameSymbol        ToolName = "RenameSymbol"
	ToolFindImplementers    ToolName = "FindImplementers"
	ToolListDocumentSymbols ToolName = "ListDocumentSymbols"
	ToolSearchSymbol        ToolName = "SearchSymbol"
	ToolFormatCode          ToolName = "FormatCode"
	ToolOrganizeImports     ToolName = "OrganizeImports"
)

// AllTools returns a list of all available tools
func AllTools() []ToolName {
	return []ToolName{
		ToolGoToDefinition,
		ToolFindReferences,
		ToolGetDiagnostics,
		ToolHover,
		ToolRenameSymbol,
		ToolFindImplementers,
		ToolListDocumentSymbols,
		ToolSearchSymbol,
		ToolFormatCode,
		ToolOrganizeImports,
	}
}

// ToolConfig holds configuration for which tools should be enabled
type ToolConfig struct {
	// EnabledTools is a set of tools that should be enabled
	// If nil, all tools are enabled (default behavior)
	EnabledTools map[ToolName]bool

	// AllEnabled indicates whether all tools should be enabled
	AllEnabled bool
}

// NewToolConfig creates a new tool configuration
func NewToolConfig() *ToolConfig {
	return &ToolConfig{
		AllEnabled:   true,
		EnabledTools: make(map[ToolName]bool),
	}
}

// ParseToolList parses a comma-separated list of tool names
func ParseToolList(toolList string) ([]ToolName, error) {
	if toolList == "" {
		return nil, nil
	}

	parts := strings.Split(toolList, ",")
	tools := make([]ToolName, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		tool := ToolName(part)
		if !isValidTool(tool) {
			return nil, fmt.Errorf("unknown tool: %s", part)
		}
		tools = append(tools, tool)
	}

	return tools, nil
}

// ConfigureTools creates a ToolConfig based on include and exclude lists
func ConfigureTools(includeList, excludeList string) (*ToolConfig, error) {
	config := NewToolConfig()

	// If both lists are empty, enable all tools (default behavior)
	if includeList == "" && excludeList == "" {
		return config, nil
	}

	// Parse include list
	includedTools, err := ParseToolList(includeList)
	if err != nil {
		return nil, fmt.Errorf("invalid --tools flag: %w", err)
	}

	// Parse exclude list
	excludedTools, err := ParseToolList(excludeList)
	if err != nil {
		return nil, fmt.Errorf("invalid --exclude-tools flag: %w", err)
	}

	// If include list is specified, only those tools are enabled
	if len(includedTools) > 0 {
		config.AllEnabled = false
		for _, tool := range includedTools {
			config.EnabledTools[tool] = true
		}
		// Remove any excluded tools
		for _, tool := range excludedTools {
			delete(config.EnabledTools, tool)
		}
	} else if len(excludedTools) > 0 {
		// If only exclude list is specified, enable all except excluded
		config.AllEnabled = false
		for _, tool := range AllTools() {
			config.EnabledTools[tool] = true
		}
		for _, tool := range excludedTools {
			delete(config.EnabledTools, tool)
		}
	}

	return config, nil
}

// IsToolEnabled checks if a specific tool is enabled
func (c *ToolConfig) IsToolEnabled(name string) bool {
	if c == nil || c.AllEnabled {
		return true
	}

	toolName := ToolName(name)
	return c.EnabledTools[toolName]
}

// GetEnabledTools returns a list of enabled tool names
func (c *ToolConfig) GetEnabledTools() []string {
	if c == nil || c.AllEnabled {
		tools := AllTools()
		result := make([]string, len(tools))
		for i, tool := range tools {
			result[i] = string(tool)
		}
		return result
	}

	result := make([]string, 0, len(c.EnabledTools))
	for tool, enabled := range c.EnabledTools {
		if enabled {
			result = append(result, string(tool))
		}
	}
	return result
}

// PrintToolList prints a formatted list of available tools with descriptions
func PrintToolList() {
	fmt.Println("Available MCP Tools:")
	fmt.Println()

	tools := []struct {
		name        ToolName
		description string
	}{
		{ToolGoToDefinition, "Navigate to the definition of a symbol"},
		{ToolFindReferences, "Find all references to a symbol"},
		{ToolGetDiagnostics, "Get diagnostics and errors for a file"},
		{ToolHover, "Get hover information for a symbol"},
		{ToolRenameSymbol, "Rename a symbol across the codebase"},
		{ToolFindImplementers, "Find implementations of an interface"},
		{ToolListDocumentSymbols, "List all symbols in a document"},
		{ToolSearchSymbol, "Search for symbols across the workspace"},
		{ToolFormatCode, "Format Go source code"},
		{ToolOrganizeImports, "Organize import statements"},
	}

	for _, tool := range tools {
		fmt.Printf("  %-24s %s\n", tool.name, tool.description)
	}

	fmt.Println()
	fmt.Println("Usage examples:")
	fmt.Println("  mcp-gopls -tools=GoToDefinition,FindReferences")
	fmt.Println("  mcp-gopls -exclude-tools=FormatCode,OrganizeImports")
}

// isValidTool checks if a tool name is valid
func isValidTool(name ToolName) bool {
	for _, tool := range AllTools() {
		if tool == name {
			return true
		}
	}
	return false
}
