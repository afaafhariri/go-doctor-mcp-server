package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go-mcp-server/internal/tools/code"
	"go-mcp-server/internal/tools/docs"
)

func main() {
	project := flag.String("project", "", "Google Cloud Project ID for Vertex AI")
	location := flag.String("location", "us-central1", "Google Cloud Location for Vertex AI")
	useHTTP := flag.Bool("http", false, "Use Streamable HTTP transport instead of stdio")
	listen := flag.String("listen", ":8080", "Address to listen on when using HTTP transport")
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

	if *useHTTP {
		runHTTP(server, *listen)
	} else {
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}
}

func runHTTP(server *mcp.Server, addr string) {
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)

	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)

	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("http shutdown: %v", err)
		}
	}()

	log.Printf("listening on %s", addr)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server: %v", err)
	}
}
