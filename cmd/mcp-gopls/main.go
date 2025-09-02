package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/yantrio/mcp-gopls/internal/config"
	"github.com/yantrio/mcp-gopls/internal/server"
)

func main() {
	var (
		goplsPath     string
		workspaceRoot string
		version       bool
		listTools     bool
		tools         string
		excludeTools  string
	)

	flag.StringVar(&goplsPath, "gopls", "", "Path to gopls binary (defaults to 'gopls' in PATH)")
	flag.StringVar(&workspaceRoot, "workspace", "", "Workspace root directory (defaults to current directory)")
	flag.BoolVar(&version, "version", false, "Print version and exit")
	flag.BoolVar(&listTools, "list-tools", false, "List available tools and exit")
	flag.StringVar(&tools, "tools", "", "Comma-separated list of tools to enable (e.g., GoToDefinition,FindReferences)")
	flag.StringVar(&excludeTools, "exclude-tools", "", "Comma-separated list of tools to exclude")
	flag.Parse()

	if version {
		fmt.Println("mcp-gopls version 1.0.0")
		os.Exit(0)
	}

	if listTools {
		config.PrintToolList()
		os.Exit(0)
	}

	// Use environment variables if flags not provided
	if goplsPath == "" {
		goplsPath = os.Getenv("GOPLS_PATH")
	}
	if workspaceRoot == "" {
		workspaceRoot = os.Getenv("MCP_GOPLS_WORKSPACE")
	}

	// Configure tools based on flags
	toolConfig, err := config.ConfigureTools(tools, excludeTools)
	if err != nil {
		log.Fatalf("Invalid tool configuration: %v", err)
	}

	// Log enabled tools
	enabledTools := toolConfig.GetEnabledTools()
	if len(enabledTools) == 0 {
		log.Fatalf("No tools enabled. Use --list-tools to see available tools.")
	}
	log.Printf("Enabled tools: %v", enabledTools)

	// Create and start server with tool configuration
	srv, err := server.New(goplsPath, workspaceRoot, toolConfig)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	log.Println("Starting mcp-gopls server...")
	if err := srv.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
