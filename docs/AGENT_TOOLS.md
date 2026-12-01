# Handing downloads to GoDownload (for GoCode and other apps)

Apps can give GoDownload their downloads through two MCP tools, served by
Giode's MCP server.

## Reaching GoDownload

Start GoDownload with the MCP server on, on a free local port:

```
GIODE_MCP=1 GIODE_MCP_ADDR=127.0.0.1:<port> GoDownload
```

and connect to `http://127.0.0.1:<port>/mcp`.

If GoDownload is already open, that start hands its arguments to the open
window and exits. GoDownload turns the requested address into an argument
before handing over, so the open window starts serving the two tools on
`127.0.0.1:<port>` and the same URL works. Only loopback addresses are served.
The open window comes to the front, as for any second launch.

The tools are listed as soon as the server answers; until the download list
has loaded (a moment after start) they return "GoDownload is still
starting", so retry briefly.

## `add_download`

| Argument | Type | |
| --- | --- | --- |
| `url` | string | http or https |
| `folder` | string | absolute folder; created if missing |
| `file_name` | string | plain file name (no folders), used as is |

Returns `{"id": "<download id>"}`.

The file is saved at exactly `folder/file_name`, replacing a file already
there once the download completes (until then it downloads to
`file_name.gdpart`). It starts at once, ahead of the queue and its limit.
The download also appears in GoDownload's list.

## `get_download`

| Argument | Type |
| --- | --- |
| `id` | string |

Returns:

```json
{
  "status": "queued | downloading | paused | completed | failed",
  "bytes_done": 123456,
  "bytes_total": 987654,
  "path": "/absolute/path/of/the/file",
  "error": "why it failed, when status is failed"
}
```

- `bytes_total` is 0 while the size isn't known.
- `path` is set when `status` is `completed`.
- Byte counts are live, so polling every half second shows smooth progress.
- An unknown `id` is an error ("download not found"), for example after the
  user removed the download from the list.
