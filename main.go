package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/tools"
	"weeek-mcp/internal/weeek"
)

func main() {
	token := os.Getenv("WEEEK_TOKEN")
	if token == "" {
		log.Fatal("WEEEK_TOKEN environment variable is required")
	}

	client, err := weeek.NewClient(token)
	if err != nil {
		log.Fatalf("create weeek client: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "weeek-mcp", Version: "0.1.0"}, nil)
	tools.Register(server, client)

	// stdout is used exclusively for the MCP protocol.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
