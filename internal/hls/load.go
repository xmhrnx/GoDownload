package hls

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/godownload/godownload/internal/httpdl"
)

// Extension is the container the stream is in: ".mp4" for fMP4, else ".ts".
func Extension(ctx context.Context, client *http.Client, r httpdl.Request) (string, error) {
	pl, err := load(ctx, client, r)
	if err != nil {
		return "", err
	}
	if pl.Init != "" {
		return ".mp4", nil
	}
	return ".ts", nil
}

// load fetches the playlist, following a master playlist to its best variant.
func load(ctx context.Context, client *http.Client, r httpdl.Request) (*Playlist, error) {
	for range 3 {
		body, base, err := get(ctx, client, r)
		if err != nil {
			return nil, err
		}
		pl, variants, err := parse(body, base)
		body.Close()
		if err != nil {
			return nil, err
		}
		if len(variants) == 0 {
			return pl, nil
		}
		r.URL = best(variants).URL
	}
	return nil, errors.New("playlist nests too deeply")
}

func get(ctx context.Context, client *http.Client, r httpdl.Request) (io.ReadCloser, *url.URL, error) {
	req, err := r.Build(ctx)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, nil, &httpdl.StatusError{Code: resp.StatusCode}
	}
	return resp.Body, resp.Request.URL, nil
}
