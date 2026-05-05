package code

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/genai"
)

const systemPrompt = `You are an expert Go code reviewer with deep knowledge of Go best practices, idioms, and the conventions established by the Go community. Analyze the provided Go code and return a comprehensive review as a Markdown document.

Your review must cover the following areas when relevant:

1. **Correctness** — logic errors, potential bugs, incorrect assumptions, unhandled edge cases
2. **Go Idioms** — Go-specific patterns, idiomatic use of interfaces, embedding, and type assertions
3. **Error Handling** — proper propagation, sentinel errors, wrapping with context, avoiding silent failures
4. **Performance** — unnecessary allocations, inefficient data structures, missing pre-allocation, string building
5. **Readability** — naming conventions (MixedCaps, short variable names in short scopes), code clarity, unnecessary comments
6. **Concurrency** — goroutine leaks, missing synchronization, incorrect use of channels or mutexes
7. **Security** — input validation, injection risks, insecure defaults, credential exposure
8. **Testability** — tight coupling, unexported internals that hinder testing, missing interfaces
9. **Package & API Design** — exported surface, godoc comments, package naming, cohesion
10. **Standard Library Usage** — opportunities to replace custom code with stdlib equivalents

Format:
- Use a Markdown heading for each relevant section.
- Under each section, list findings as bullet points.
- For each finding, include the specific location (function name and line number when possible), a clear explanation of the problem, and a concrete suggested fix.
- If an area has no issues, omit that section entirely.
- End with a brief **Summary** section (2–4 sentences) highlighting the most impactful improvements.
- Be direct and actionable. Prefer specific fixes over general observations.`

// Config holds the Vertex AI configuration required by the code_review tool.
type Config struct {
	Project  string
	Location string
}

type args struct {
	Code string `json:"code" jsonschema:"The Go source code to review"`
	Hint string `json:"hint,omitempty" jsonschema:"Optional guidance for the reviewer (e.g. 'focus on security' or 'help me simplify this code')"`
}

// Register adds the code_review tool to the MCP server.
func Register(server *mcp.Server, cfg Config) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "code_review",
		Description: "Analyze Go code and return a list of improvements following Go community best practices",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in args) (*mcp.CallToolResult, any, error) {
		return handler(ctx, in, cfg)
	})
}

func handler(ctx context.Context, in args, cfg Config) (*mcp.CallToolResult, any, error) {
	if cfg.Project == "" {
		return errorResult("Google Cloud Project ID is required; start the server with --project <id>"), nil, nil
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Project:  cfg.Project,
		Location: cfg.Location,
		Backend:  genai.BackendVertexAI,
	})
	if err != nil {
		return errorResult(fmt.Sprintf("failed to create Vertex AI client: %v", err)), nil, nil
	}

	prompt := buildPrompt(in.Code, in.Hint)

	resp, err := client.Models.GenerateContent(ctx, "gemini-2.5-pro", genai.Text(prompt), &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: systemPrompt}},
		},
	})
	if err != nil {
		return errorResult(fmt.Sprintf("failed to generate review: %v", err)), nil, nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: resp.Text()}},
	}, nil, nil
}

func buildPrompt(code, hint string) string {
	prompt := "Review the following Go code:\n\n```go\n" + code + "\n```"
	if hint != "" {
		prompt += "\n\nAdditional guidance: " + hint
	}
	return prompt
}

func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}
