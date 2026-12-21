# Linkding MCP Server

![MCP Server](https://badge.mcpx.dev?type=server)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/chickenzord/linkding-mcp)
[![Go Report Card](https://goreportcard.com/badge/github.com/chickenzord/linkding-mcp)](https://goreportcard.com/report/github.com/chickenzord/linkding-mcp)
![Go Build](https://github.com/chickenzord/linkding-mcp/actions/workflows/go.yml/badge.svg?branch=main)
![Docker Build](https://github.com/chickenzord/linkding-mcp/actions/workflows/docker.yml/badge.svg?branch=main)
![Code License](https://img.shields.io/github/license/chickenzord/linkding-mcp)

A Model Context Protocol (MCP) server that provides seamless integration with [Linkding](https://linkding.link/), a self-hosted bookmark manager. This server enables AI assistants like Claude to interact with your Linkding bookmarks through standardized MCP tools.

## Features

- 🔍 **Search Bookmarks** - Find bookmarks by query with customizable limits
- ➕ **Create Bookmarks** - Add new bookmarks with titles, descriptions, and tags
- ✏️ **Manage Bookmarks** - Look up, update, archive, and delete bookmarks
- 🏷️ **Manage Tags** - List, create, and delete tags
- 🚀 **Dual Mode Support** - Run via stdio (MCP standard) or HTTP server
- 🐳 **Docker Ready** - Multi-stage Alpine-based container
- 🔒 **Secure** - Runs as non-root user with minimal dependencies

## Tools Available

### `search_bookmarks`
Search through your Linkding bookmarks.

**Parameters:**
- `query` (string, optional): Search phrase to filter bookmarks
- `limit` (number, optional): Maximum results to return (default: 20)
- `offset` (number, optional): Number of results to skip, for pagination (default: 0)
- `archived` (boolean, optional): Search archived bookmarks instead of active ones
- `bundle_id` (number, optional): Only return bookmarks matched by this bundle
- `added_since` / `modified_since` (string, optional): ISO 8601 date, e.g. `2025-01-01T00:00:00Z`

### `get_bookmark`
Get a single bookmark by `id`.

### `check_url`
Check whether a `url` is already bookmarked. Also returns the title and description of the website and the tags that Linkding would add automatically.

### `create_bookmark` 
Create a new bookmark in Linkding.

**Parameters:**
- `url` (string, required): The URL to bookmark
- `title` (string, optional): Title for the bookmark
- `description` (string, optional): Description of the bookmark  
- `tags` (array of strings, optional): Tags to associate with the bookmark
- `notes` (string, optional): Personal notes
- `unread`, `shared`, `archived` (boolean, optional): State of the new bookmark

If the URL is already bookmarked, Linkding updates the existing bookmark.

### `update_bookmark`
Update a bookmark. Parameters that are not provided are left unchanged.

**Parameters:**
- `id` (number, required): ID of the bookmark
- `url`, `title`, `description`, `notes` (string, optional): New values
- `tags` (array of strings, optional): Replaces all existing tags, an empty list removes them
- `unread`, `shared` (boolean, optional): New state

### `archive_bookmark` / `unarchive_bookmark`
Move a bookmark to the archive or back, by `id`.

### `delete_bookmark`
Permanently delete a bookmark by `id`.

### `get_tags`
Retrieve available tags from Linkding.

**Parameters:**
- `limit` (number, optional): Maximum number of tags to return (default: 50)
- `offset` (number, optional): Number of tags to skip, for pagination (default: 0)

### `create_tag`
Create a tag with the given `name`.

### `delete_tag`
Permanently delete a tag by `id` and remove it from all bookmarks.

### `get_bundles`
Retrieve bundles (saved searches), to be used as `bundle_id` in `search_bookmarks`. Supports `limit` (default: 50) and `offset`.

## Installation

### Prerequisites

- [Linkding](https://linkding.link/) instance running and accessible
- Linkding API token (generate in your Linkding admin panel)

### Option 1: Docker (Recommended)

```bash
# Pull the image
docker pull ghcr.io/chickenzord/linkding-mcp:latest

# Run in stdio mode (for MCP clients)
docker run --rm -i \
  -e LINKDING_URL="https://your-linkding.example.com" \
  -e LINKDING_API_TOKEN="your-api-token" \
  ghcr.io/chickenzord/linkding-mcp:latest stdio

# Run in HTTP mode  
docker run --rm -p 8080:8080 \
  -e LINKDING_URL="https://your-linkding.example.com" \
  -e LINKDING_API_TOKEN="your-api-token" \
  -e MCP_AUTH_TOKEN="your-random-secret" \
  -e BIND_ADDR=":8080" \
  ghcr.io/chickenzord/linkding-mcp:latest http
```

### Option 2: Homebrew (macOS/Linux)

```bash
# Add the tap
brew tap chickenzord/tap

# Install linkding-mcp
brew install linkding-mcp

# Install latest development version
brew install --HEAD linkding-mcp
```

### Option 3: Go Install

```bash
go install github.com/chickenzord/linkding-mcp/cmd/linkding-mcp@latest
```

### Option 4: Build from Source

```bash
git clone https://github.com/chickenzord/linkding-mcp.git
cd linkding-mcp
go build -o linkding-mcp ./cmd/linkding-mcp
```

## Configuration

### Environment Variables

- `LINKDING_URL` (required): Your Linkding instance URL
- `LINKDING_API_TOKEN` (required): API token from your Linkding admin panel
- `BIND_ADDR` (optional): HTTP server bind address (default: ":8080")
- `MCP_AUTH_TOKEN` (optional, HTTP mode only): Bearer token that clients must send. Strongly recommended, see [Securing HTTP mode](#securing-http-mode)

### Securing HTTP mode

The server uses your Linkding API token for every request. Without `MCP_AUTH_TOKEN`, anyone who can reach the HTTP port can read, change, and delete bookmarks.

- Set `MCP_AUTH_TOKEN` to a random value, e.g. from `openssl rand -hex 32`. Clients then have to send `Authorization: Bearer <token>`.
- Use TLS (e.g. a reverse proxy) when the server is reachable over a network.
- For local use, bind to `127.0.0.1:8080`. Requests arriving on a loopback address must then have a loopback `Host` header, so a reverse proxy on the same host has to rewrite it.

### Getting Your Linkding API Token

1. Log into your Linkding instance
2. Go to Settings → Integrations
3. Generate a new API token
4. Copy the token for use with this MCP server

## MCP Client Configuration

### Claude Desktop

Add to your Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`  
**Windows**: `%APPDATA%/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "linkding": {
      "command": "docker",
      "args": [
        "run", "--rm", "-i",
        "-e", "LINKDING_URL=https://your-linkding.example.com",
        "-e", "LINKDING_API_TOKEN=your-api-token",
        "ghcr.io/chickenzord/linkding-mcp:latest",
        "stdio"
      ]
    }
  }
}
```

Or if using a local binary:

```json
{
  "mcpServers": {
    "linkding": {
      "command": "linkding-mcp",
      "args": ["stdio"],
      "env": {
        "LINKDING_URL": "https://your-linkding.example.com",
        "LINKDING_API_TOKEN": "your-api-token"
      }
    }
  }
}
```

### VS Code with MCP Extension

```json
{
  "mcp.servers": [
    {
      "name": "linkding",
      "command": "linkding-mcp",
      "args": ["stdio"],
      "env": {
        "LINKDING_URL": "https://your-linkding.example.com", 
        "LINKDING_API_TOKEN": "your-api-token"
      }
    }
  ]
}
```

### Other MCP Clients

For any MCP-compatible client, use:
- **Command**: `linkding-mcp stdio` (or Docker equivalent)
- **Transport**: stdio
- **Environment**: Set `LINKDING_URL` and `LINKDING_API_TOKEN`

## Usage Examples

Once configured with an MCP client, you can use natural language commands:

- *"Search for bookmarks about golang"*
- *"Create a bookmark for https://example.com with title 'Example Site' and tags 'reference', 'tools'"*
- *"Show me all my tags"*
- *"Find bookmarks related to kubernetes"*

## Development

### Running Locally

```bash
# Set environment variables
export LINKDING_URL="https://your-linkding.example.com"
export LINKDING_API_TOKEN="your-api-token"

# Run in stdio mode
go run ./cmd/linkding-mcp stdio

# Run in HTTP mode  
go run ./cmd/linkding-mcp http
```

### Testing

```bash
# Run tests
go test ./...

# Test with a real Linkding instance
go run ./cmd/linkding-mcp stdio < test-requests.json
```

### Building

```bash
# Build binary
go build -o linkding-mcp ./cmd/linkding-mcp

# Build Docker image
docker build -t linkding-mcp .
```

## Docker Compose Example

```yaml
version: '3.8'
services:
  linkding-mcp:
    image: ghcr.io/chickenzord/linkding-mcp:latest
    environment:
      - LINKDING_URL=https://your-linkding.example.com
      - LINKDING_API_TOKEN=your-api-token
      - MCP_AUTH_TOKEN=your-random-secret
      - BIND_ADDR=:8080
    ports:
      - "8080:8080"
    command: ["http"]
```

## API Reference

HTTP mode serves the MCP streamable HTTP transport. There is a single endpoint which answers on any path, e.g. `http://localhost:8080/`. The MCP method (`initialize`, `tools/list`, `tools/call`, ...) is part of the JSON-RPC request body, not of the URL.

See the [MCP specification](https://spec.modelcontextprotocol.io/) for detailed API documentation.

## Troubleshooting

### Common Issues

**Authentication Error**: Verify your `LINKDING_API_TOKEN` is correct and has proper permissions.

**Connection Error**: Ensure your `LINKDING_URL` is accessible and includes the protocol (https://).

**Permission Denied**: If running Docker, ensure the container can access your Linkding instance (check firewalls/networks).

### Logs

Container logs:
```bash
docker logs <container-id>
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)  
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Related Projects

- [Linkding](https://linkding.link/) - The self-hosted bookmark manager
- [MCP Specification](https://spec.modelcontextprotocol.io/) - Model Context Protocol specification
- [Claude Desktop](https://claude.ai/desktop) - AI assistant with MCP support

## Support

- 🐛 **Bug Reports**: [GitHub Issues](https://github.com/chickenzord/linkding-mcp/issues)
- 💡 **Feature Requests**: [GitHub Discussions](https://github.com/chickenzord/linkding-mcp/discussions)
- 📖 **Documentation**: [Wiki](https://github.com/chickenzord/linkding-mcp/wiki)

---

Built with ❤️ for the MCP ecosystem
