package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	listTools := flag.Bool("tools-list", false, "List available tools on the server")
	toolCall := flag.Bool("tool-call", false, "Call a tool: --tool-call <name> [args...]")
	project := flag.String("project", os.Getenv("GOOGLE_CLOUD_PROJECT"), "Google Cloud Project ID for Vertex AI")
	location := flag.String("location", "us-central1", "Google Cloud Location for Vertex AI")
	addr := flag.String("addr", "", "Streamable HTTP server address (e.g. http://localhost:8080/mcp); defaults to command transport")
	flag.Parse()

	if !*listTools && !*toolCall {
		log.Fatal("specify --tools-list or --tool-call <name> [args...]")
	}

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)

	var transport mcp.Transport
	if *addr != "" {
		transport = &mcp.StreamableClientTransport{Endpoint: *addr}
	} else {
		transport = &mcp.CommandTransport{
			Command: exec.Command("./bin/server",
				"--project", *project,
				"--location", *location,
			),
		}
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer session.Close()

	if *listTools {
		result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			log.Fatalf("list-tools: %v", err)
		}
		for _, t := range result.Tools {
			fmt.Printf("- %s: %s\n", t.Name, t.Description)
		}
		return
	}

	posArgs := flag.Args()
	if len(posArgs) == 0 {
		log.Fatal("--tool-call requires a tool name")
	}
	toolName := posArgs[0]
	toolArgs := buildArgs(toolName, posArgs[1:])

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      toolName,
		Arguments: toolArgs,
	})
	if err != nil {
		log.Fatalf("call-tool: %v", err)
	}
	for _, content := range result.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			fmt.Println(tc.Text)
		}
	}
}

func buildArgs(toolName string, posArgs []string) map[string]any {
	switch toolName {
	case "read_docs":
		m := map[string]any{}
		if len(posArgs) > 0 {
			m["package"] = posArgs[0]
		}
		if len(posArgs) > 1 {
			m["symbol"] = posArgs[1]
		}
		return m
	case "code_review":
		m := map[string]any{}
		if len(posArgs) > 0 {
			content, err := os.ReadFile(posArgs[0])
			if err != nil {
				log.Fatalf("reading file %s: %v", posArgs[0], err)
			}
			m["code"] = string(content)
		}
		if len(posArgs) > 1 {
			m["hint"] = posArgs[1]
		}
		return m
	default:
		return map[string]any{}
	}
}
