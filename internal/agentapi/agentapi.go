// Package agentapi lets other apps (GoCode) hand downloads to GoDownload
// through MCP tools on Giode's MCP server. It has no UI code.
package agentapi

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
)

// AddInput is add_download's arguments.
type AddInput struct {
	URL      string `json:"url" description:"http or https address of the file"`
	Folder   string `json:"folder" description:"absolute folder to save into; created if missing"`
	FileName string `json:"file_name" description:"the file's name in that folder, used as is; a file already there is replaced"`
}

// AddOutput is add_download's result.
type AddOutput struct {
	ID string `json:"id"`
}

// GetInput is get_download's arguments.
type GetInput struct {
	ID string `json:"id" description:"the id add_download returned"`
}

// GetOutput is get_download's result.
type GetOutput struct {
	Status     string `json:"status" description:"queued, downloading, paused, completed or failed"`
	BytesDone  int64  `json:"bytes_done"`
	BytesTotal int64  `json:"bytes_total" description:"0 while the size isn't known"`
	Path       string `json:"path,omitempty" description:"the finished file, once completed"`
	Error      string `json:"error,omitempty" description:"why it failed"`
}

// ErrStarting means the app hasn't finished starting; try again shortly.
var ErrStarting = errors.New("GoDownload is still starting; try again in a moment")

// Tools are the MCP tools to register on the app. They're registered as soon
// as the app exists, so a client sees them on its first look; m returns nil
// until the download manager is running.
func Tools(m func() *manager.Manager) []mcp.Tool {
	return []mcp.Tool{
		mcp.Func("add_download",
			"Starts downloading a URL to folder/file_name at once, ahead of the queue. Returns {\"id\"} for get_download.",
			func(ctx context.Context, in AddInput) (any, error) {
				if mgr := m(); mgr != nil {
					return Add(mgr, in)
				}
				return nil, ErrStarting
			}),
		mcp.Func("get_download",
			"Reports a download started with add_download: status, bytes done and total, and the file's path once completed.",
			func(ctx context.Context, in GetInput) (any, error) {
				if mgr := m(); mgr != nil {
					return Get(mgr, in)
				}
				return nil, ErrStarting
			}),
	}
}

// Add starts a download exactly where asked.
func Add(m *manager.Manager, in AddInput) (AddOutput, error) {
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return AddOutput{}, errors.New("url must be an http or https address")
	}
	folder := filepath.Clean(in.Folder)
	id, err := m.Add(manager.AddRequest{
		Kind:     model.KindHTTP,
		URL:      in.URL,
		Name:     in.FileName,
		Dir:      folder,
		Category: categorize.ByName(in.FileName, ""),
		Size:     -1,
		Exact:    true,
		Urgent:   true,
	})
	if err != nil {
		return AddOutput{}, err
	}
	return AddOutput{ID: id}, nil
}

// Get reports a download in add_download's terms.
func Get(m *manager.Manager, in GetInput) (GetOutput, error) {
	r, err := m.Report(strings.TrimSpace(in.ID))
	if err != nil {
		return GetOutput{}, err
	}
	out := GetOutput{Status: status(r.Status), BytesDone: r.Done, BytesTotal: max(r.Size, 0)}
	switch out.Status {
	case "completed":
		out.Path = r.Path
		if out.BytesTotal == 0 {
			out.BytesTotal = r.Done
		}
	case "failed":
		out.Error = r.Error
	}
	return out, nil
}

// status maps GoDownload's states onto the five the tools promise.
func status(s model.Status) string {
	switch s {
	case model.StatusQueued:
		return "queued"
	case model.StatusPaused:
		return "paused"
	case model.StatusCompleted, model.StatusSeeding:
		return "completed"
	case model.StatusFailed:
		return "failed"
	default: // connecting, downloading, verifying the checksum
		return "downloading"
	}
}
