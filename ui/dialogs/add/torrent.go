package add

import (
	"errors"
	"io"
)

// ReadTorrent closes the selected file and rejects oversized metainfo instead
// of passing a truncated torrent to the inspector.
func ReadTorrent(f io.ReadCloser) ([]byte, error) {
	const maxSize = 32 << 20
	b, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	if len(b) > maxSize {
		return nil, errors.New("torrent file exceeds 32 MiB")
	}
	return b, nil
}
