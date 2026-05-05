package main

import (
	"context"
	"flag"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go-mcp-server/internal/tools/code"
	"go-mcp-server/internal/tools/docs"
)

func main() {
	project := flag.String("project", "", "Google Cloud Project ID for Vertex AI")
	location := flag.String("location", "us-central1", "Google Cloud Location for Vertex AI")
	flag.Parse()

	server := mcp.NewServer(&mcp.Implementation{Name: "go-mcp-server", Version: "v1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "hello_world",
		Description: "Returns a hello world greeting",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello, MCP world!"},
			},
		}, nil, nil
	})

	docs.Register(server)
	code.Register(server, code.Config{
		Project:  *project,
		Location: *location,
	})

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
