package main

import (
	"context"
	"fmt"
	"os"

	"github.com/chickenzord/linkding-mcp/internal/server"
	"github.com/chickenzord/linkding-mcp/internal/version"
)

func main() {
	ctx := context.Background()

	bindAddr := os.Getenv("BIND_ADDR")
	linkdingURL := os.Getenv("LINKDING_URL")
	apiToken := os.Getenv("LINKDING_API_TOKEN")
	authToken := os.Getenv("MCP_AUTH_TOKEN")

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <mode>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Modes: stdio, http, version\n")
		os.Exit(1)
	}

	mode := os.Args[1]

	if mode == "version" {
		versionInfo := version.Get()
		fmt.Println(versionInfo.String())
		os.Exit(0)
	}

	if bindAddr == "" {
		bindAddr = ":8080"
	}

	if linkdingURL == "" {
		fmt.Fprintf(os.Stderr, "Error: LINKDING_URL environment variable is required\n")
		os.Exit(1)
	}

	if apiToken == "" {
		fmt.Fprintf(os.Stderr, "Error: LINKDING_API_TOKEN environment variable is required\n")
		os.Exit(1)
	}

	mcpServer := server.NewMCP(linkdingURL, apiToken)

	switch mode {
	case "http":
		fmt.Printf("Starting Linkding-MCP HTTP server on %s\n", bindAddr)

		if authToken == "" {
			fmt.Fprintf(os.Stderr, "Warning: MCP_AUTH_TOKEN is not set, anyone who can reach %s can access your bookmarks\n", bindAddr)
		}

		if err := mcpServer.RunHTTP(ctx, bindAddr, authToken); err != nil {
			fmt.Fprintf(os.Stderr, "Error running MCP server: %v\n", err)
			os.Exit(1)
		}
	case "stdio":
		if err := mcpServer.RunStdio(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Error running MCP server: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Error: Unknown mode %s\n", mode)
		os.Exit(1)
	}
}
