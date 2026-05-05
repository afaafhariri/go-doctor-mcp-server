package docs

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type args struct {
	Package string `json:"package" jsonschema:"Go package path (e.g. fmt or github.com/foo/bar)"`
	Symbol  string `json:"symbol,omitempty" jsonschema:"Optional symbol within the package (e.g. Println)"`
}

func Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "read_docs",
		Description: "Return Go documentation for a package or symbol using go doc",
	}, handler)
}

func handler(_ context.Context, _ *mcp.CallToolRequest, in args) (*mcp.CallToolResult, any, error) {
	cmdArgs := []string{"doc", in.Package}
	if in.Symbol != "" {
		cmdArgs = append(cmdArgs, in.Symbol)
	}

	out, err := exec.Command("go", cmdArgs...).CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("error: %v\n%s", err, text)},
			},
			IsError: true,
		}, nil, nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}, nil, nil
}
