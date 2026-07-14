// engram-mcp is the standalone Model Context Protocol server for Engram.
//
// Most deployments do NOT need this binary: the Engram server already exposes a
// built-in Streamable-HTTP MCP endpoint at /mcp, so any client connects with one
// command and no local process:
//
//	claude mcp add --transport http engram \
//	  "http://localhost:8080/mcp?agent_id=your-agent-id" \
//	  --header "Authorization: Bearer mk_..."
//
// Use this binary only when you need a local stdio process (offline, or a host
// that cannot reach the server over HTTP).
//
// Usage:
//
//	engram-mcp [--transport stdio|sse|http] [--addr :3742]
//
// Environment variables:
//
//	ENGRAM_API_URL    Engram server URL (default: http://localhost:8080)
//	ENGRAM_API_KEY    API key (mk_... or rk_...)
//	ENGRAM_AGENT_ID   Default agent ID used when a tool call omits agent_id
//	ENGRAM_MCP_TOKEN  Bearer token required on the sse/http transports.
//
// Claude Desktop config (~/.claude/claude_desktop_config.json):
//
//	{
//	  "mcpServers": {
//	    "engram": {
//	      "command": "engram-mcp",
//	      "args": ["--transport", "stdio"],
//	      "env": {
//	        "ENGRAM_API_URL": "http://localhost:8080",
//	        "ENGRAM_API_KEY": "mk_...",
//	        "ENGRAM_AGENT_ID": "..."
//	      }
//	    }
//	  }
//	}
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Harshitk-cp/engram/mcp"
	"github.com/Harshitk-cp/engram/mcp/transports"
)

func main() {
	transport := flag.String("transport", "stdio", "Transport: stdio, sse, or http")
	addr := flag.String("addr", "127.0.0.1:3742", "Listen address for sse and http transports")
	flag.Parse()

	apiURL := envOr("ENGRAM_API_URL", "http://localhost:8080")
	apiKey := os.Getenv("ENGRAM_API_KEY")
	agentID := os.Getenv("ENGRAM_AGENT_ID")

	if apiKey == "" {
		log.Fatal("ENGRAM_API_KEY is required")
	}

	client := mcp.NewClient(apiURL, apiKey, agentID)

	server := mcp.NewServer("engram", "0.1.0")
	mcp.RegisterTools(server, client)
	mcp.RegisterResources(server, client)

	ctx := context.Background()

	switch *transport {
	case "stdio":
		log.SetOutput(os.Stderr) // keep stderr for diagnostics; stdout is the MCP channel
		log.Printf("engram-mcp started (stdio, api_url=%s, agent_id=%q)", apiURL, agentID)
		if err := transports.Stdio(ctx, server); err != nil {
			log.Fatalf("stdio transport error: %v", err)
		}

	case "sse":
		sseServer := transports.NewSSEServer(server)
		log.Printf("engram-mcp SSE transport listening on %s", *addr)
		if err := serveNetwork(*addr, sseServer.Handler()); err != nil {
			log.Fatalf("SSE server error: %v", err)
		}

	case "http":
		httpServer := transports.NewHTTPServer(server)
		log.Printf("engram-mcp HTTP transport listening on %s", *addr)
		if err := serveNetwork(*addr, httpServer.Handler()); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown transport %q — use stdio, sse, or http\n", *transport)
		os.Exit(1)
	}
}

// serveNetwork starts an HTTP listener for the sse/http transports.
func serveNetwork(addr string, handler http.Handler) error {
	token := os.Getenv("ENGRAM_MCP_TOKEN")
	if token == "" && !transports.IsLoopbackAddr(addr) {
		log.Fatalf("refusing to listen on %q without ENGRAM_MCP_TOKEN: the transport exposes the configured API key to anyone who can reach it (bind 127.0.0.1 or set a token)", addr)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           transports.Guard(handler, token),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
