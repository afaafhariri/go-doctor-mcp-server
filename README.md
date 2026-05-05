# go-mcp-server

A Model Context Protocol (MCP) server written in Go, built on the [official Go SDK for MCP](https://github.com/modelcontextprotocol/go-sdk). It communicates over stdio and ships with a companion CLI client for testing.

## Table of Contents

- [Overview](#overview)
- [Tools](#tools)
- [Prerequisites](#prerequisites)
- [Building](#building)
- [User Guide](#user-guide)
  - [Listing tools](#listing-tools)
  - [Calling hello_world](#calling-hello_world)
  - [Calling read_docs](#calling-read_docs)
- [Connecting to an MCP host](#connecting-to-an-mcp-host)
- [Developer Guide](#developer-guide)
  - [Project layout](#project-layout)
  - [How the server works](#how-the-server-works)
  - [How the client works](#how-the-client-works)
  - [Adding a new tool](#adding-a-new-tool)

---

## Overview

MCP (Model Context Protocol) is an open protocol that lets AI assistants discover and call tools exposed by external servers. This project implements a minimal MCP server that runs over stdio transport, making it easy to integrate with any MCP-compatible host (Claude Desktop, VS Code extensions, custom agents, etc.).

The repository also includes a test client that spawns the server as a subprocess and exercises its tools via the `CommandTransport`.

---

## Tools

| Tool | Description | Arguments |
|---|---|---|
| `hello_world` | Returns the greeting "Hello, MCP world!" | none |
| `read_docs` | Fetches Go documentation via `go doc` | `package` (required), `symbol` (optional) |

---

## Prerequisites

- **Go 1.25.6 or later** — the module is declared with `go 1.25.6` in `go.mod`.
- The `go` binary must be on `PATH` at runtime for the `read_docs` tool to work.

---

## Building

Clone the repository, then build both binaries into `./bin/`:

```bash
go build -o bin/server ./cmd/server
go build -o bin/client ./cmd/client
```

Dependencies are declared in `go.mod` and will be fetched automatically on first build. There are no external system dependencies.

---

## User Guide

All client commands below assume you have built the binaries and are running them from the project root, so that `./bin/server` is resolvable by the client.

### Listing tools

```bash
./bin/client --tools-list
```

Expected output:

```
- hello_world: Returns a hello world greeting
- read_docs: Return Go documentation for a package or symbol using go doc
```

### Calling hello_world

```bash
./bin/client --tool-call hello_world
```

Expected output:

```
Hello, MCP world!
```

### Calling read_docs

`read_docs` maps directly to `go doc`. Pass the package path as the first positional argument, and optionally a symbol name as the second.

**Standard library package:**

```bash
./bin/client --tool-call read_docs fmt
```

**Standard library symbol:**

```bash
./bin/client --tool-call read_docs fmt.Println
```

You can also pass the package and symbol as two separate arguments:

```bash
./bin/client --tool-call read_docs fmt Println
```

**Third-party / module package:**

```bash
./bin/client --tool-call read_docs github.com/modelcontextprotocol/go-sdk/mcp
```

The package must already be present in your module cache (i.e. `go get` has been run for it). The server resolves packages relative to the directory it was started from, so the project root's `go.mod` is used for module resolution.

---

## Connecting to an MCP host

Because the server speaks stdio transport, any MCP-compatible host can launch it as a subprocess. For example, to add it to **Claude Desktop**, edit its `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "go-mcp-server": {
      "command": "/absolute/path/to/bin/server"
    }
  }
}
```

The host will start the server on demand, discover its tools via the MCP `tools/list` handshake, and call them as needed.

---

## Developer Guide

### Project layout

```
.
├── bin/                        # compiled binaries (git-ignored)
│   ├── server
│   └── client
├── cmd/
│   ├── server/
│   │   └── main.go             # MCP server entry point
│   └── client/
│       └── main.go             # test client entry point
├── internal/
│   └── tools/
│       └── docs/
│           └── docs.go         # read_docs tool implementation
├── go.mod
└── go.sum
```

`cmd/hello/` is a leftover scaffold from project initialisation and is not part of the MCP surface.

### How the server works

`cmd/server/main.go` creates an `mcp.Server`, registers tools, then blocks on `server.Run` using `mcp.StdioTransport`:

```
stdin ──► MCP server ──► registered tool handlers
stdout ◄──────────────────────────────────────────
```

The SDK handles all JSON-RPC framing, the MCP handshake (`initialize` / `initialized`), and request routing. Each tool handler is a plain Go function with a typed input struct; the SDK derives the JSON Schema for the tool automatically via reflection.

Tool registration follows the same pattern every time:

```go
mcp.AddTool(server, &mcp.Tool{
    Name:        "tool_name",
    Description: "What this tool does",
}, handlerFunc)
```

### How the client works

`cmd/client/main.go` uses `mcp.CommandTransport` to spawn `./bin/server` as a subprocess and connect to it over its stdin/stdout. On connection the SDK performs the MCP handshake automatically.

The client exposes two flags:

| Flag | Behaviour |
|---|---|
| `--tools-list` | Calls `session.ListTools` and prints each tool name and description. |
| `--tool-call <name> [args...]` | Calls the named tool. Positional arguments after the tool name are mapped to the tool's input schema by `buildArgs`. |

`buildArgs` in `cmd/client/main.go` is the only place that knows how to translate CLI positional arguments into the named-parameter map each tool expects. When you add a new tool that takes arguments, add a corresponding case there.

### Adding a new tool

1. **Create a package** under `internal/tools/<name>/` with a `Register(server *mcp.Server)` function and a handler.

   ```go
   package mytool

   import (
       "context"
       "github.com/modelcontextprotocol/go-sdk/mcp"
   )

   type args struct {
       Input string `json:"input" jsonschema:"The value to process"`
   }

   func Register(server *mcp.Server) {
       mcp.AddTool(server, &mcp.Tool{
           Name:        "my_tool",
           Description: "Does something useful",
       }, handler)
   }

   func handler(_ context.Context, _ *mcp.CallToolRequest, in args) (*mcp.CallToolResult, any, error) {
       return &mcp.CallToolResult{
           Content: []mcp.Content{
               &mcp.TextContent{Text: "result: " + in.Input},
           },
       }, nil, nil
   }
   ```

2. **Register it in the server** (`cmd/server/main.go`):

   ```go
   import "go-mcp-server/internal/tools/mytool"
   // ...
   mytool.Register(server)
   ```

3. **Update the client** (`cmd/client/main.go`) if the tool takes arguments — add a case to `buildArgs`:

   ```go
   case "my_tool":
       if len(posArgs) > 0 {
           m["input"] = posArgs[0]
       }
   ```

4. Rebuild and verify:

   ```bash
   go build -o bin/server ./cmd/server && go build -o bin/client ./cmd/client
   ./bin/client --tools-list
   ./bin/client --tool-call my_tool "hello"
   ```
