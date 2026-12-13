package agentapi

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"github.com/godownload/godownload/internal/manager"
)

// argPrefix carries a requested MCP address from a second launch to the
// GoDownload already open. A second launch exits after handing over its
// command line; its environment (GIODE_MCP_ADDR) doesn't travel, so it's
// turned into this argument first.
const argPrefix = "--gocode-mcp="

// HandOffArg adds the MCP address asked for through the environment
// (GIODE_MCP=1 GIODE_MCP_ADDR=127.0.0.1:<port>, as GoCode starts GoDownload)
// to args. Call it before the app starts, with os.Args.
func HandOffArg(args []string) []string {
	addr := os.Getenv("GIODE_MCP_ADDR")
	if os.Getenv("GIODE_MCP") != "1" || addr == "" {
		return args
	}
	return append(args, argPrefix+addr)
}

// StripArg removes the hand-off argument from args, for the copy of the app
// that was itself started with MCP on and already serves the tools.
func StripArg(args []string) []string {
	var rest []string
	for _, a := range args {
		if !strings.HasPrefix(a, argPrefix) {
			rest = append(rest, a)
		}
	}
	return rest
}

// Server serves the tools on addresses requested by later launches, when
// this copy of the app wasn't started with MCP on.
type Server struct {
	m func() *manager.Manager

	mu      sync.Mutex
	serving map[string]bool
}

// NewServer prepares to serve the tools; nothing listens until Take finds a request.
func NewServer(m func() *manager.Manager) *Server {
	return &Server{m: m, serving: map[string]bool{}}
}

// Take serves the tools on the address a launch asked for, if any, and
// returns the other arguments. Errors (an address that isn't on this
// computer, a port already taken) are returned with the arguments.
func (s *Server) Take(args []string) ([]string, error) {
	var rest []string
	var addr string
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, argPrefix); ok {
			addr = v
			continue
		}
		rest = append(rest, a)
	}
	if addr == "" {
		return rest, nil
	}
	return rest, s.serve(addr)
}

func (s *Server) serve(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("MCP address %q: %w", addr, err)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("MCP address %q isn't on this computer", addr)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.serving[addr] {
		return nil
	}
	srv := mcp.NewServer("GoDownload", "1.0.0")
	for _, t := range Tools(s.m) {
		srv.AddTool(t)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("MCP for GoCode on %s: %w", addr, err)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", srv) // the path Giode's own MCP server uses
	hs := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	s.serving[addr] = true
	go func() {
		// Serve only returns when the listener fails; GoCode then falls back
		// to downloading by itself, and a later launch may ask again.
		_ = hs.Serve(ln)
		s.mu.Lock()
		delete(s.serving, addr)
		s.mu.Unlock()
	}()
	return nil
}
