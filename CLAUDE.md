# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Model Context Protocol (MCP) server written in Go that provides comprehensive SwitchBot device control to Claude Desktop. The server dynamically generates 183 tools from a YAML specification file, implementing the complete SwitchBot API v1.1.

**Key Architecture**: YAML-driven dynamic tool generation with HMAC-SHA256 authentication middleware.

## Development Commands

### Local Development

```bash
# Install dependencies
make deps

# Build the binary
make build

# Run locally (requires environment variables)
export SWITCHBOT_TOKEN='your_token'
export SWITCHBOT_SECRET='your_secret'
./mcp-switchbot

# Or use the Makefile
make run
```

### CI/CD Commands

```bash
# Run all CI checks locally
make ci

# Individual checks
make lint        # Run golangci-lint
make fmt         # Check code formatting
make fmt-fix     # Fix formatting issues
make vet         # Run go vet
make test        # Run smoke tests
```

### Docker Development

```bash
# Build Docker image
make docker-build

# Run with Docker
make docker-run

# Run with docker-compose (reads from .env file)
docker-compose up
```

### Testing

```bash
# Test tool listing
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | \
  SWITCHBOT_TOKEN=test SWITCHBOT_SECRET=test ./mcp-switchbot

# Count tools in YAML
make count-tools

# Update YAML specification from source
make update-yaml
```

### Kubernetes Deployment

```bash
# Create secrets
kubectl create secret generic switchbot-keys \
  --from-literal=token='YOUR_TOKEN' \
  --from-literal=secret='YOUR_SECRET'

# Build and push image
docker build -t your-registry/mcp-switchbot:latest .
docker push your-registry/mcp-switchbot:latest

# Edit k8s.yaml with your image URL, then deploy
kubectl apply -f k8s.yaml

# Access via kubectl exec
kubectl exec -i deployment/mcp-switchbot -- /app/mcp-switchbot
```

## Architecture

### Core Components

1. **YAML Downloader** ([main.go:253-269](main.go#L253-L269)): Downloads latest API spec from GitHub if not present
2. **YAML Parser** ([main.go:271-295](main.go#L271-L295)): Loads `mcp-server.yaml` containing 183 tool definitions
3. **Dynamic Tool Generator** ([main.go:232-250](main.go#L232-L250)): Converts YAML tools into MCP tools at runtime
4. **HMAC-SHA256 Auth** ([main.go:63-80](main.go#L63-L80)): Generates authentication headers for each request
5. **Tool Handler Factory** ([main.go:112-230](main.go#L112-L230)): Creates request handlers with parameter interpolation

### Data Flow

```
YAML Spec → Go Structs → MCP Tools → Claude Desktop
                ↓
         Tool Handlers → HMAC Auth → SwitchBot API
```

### Authentication System

SwitchBot API requires HMAC-SHA256 signatures calculated as:
```
signature = HMAC-SHA256(secret, token + timestamp + nonce)
```

The `getAuthHeaders` function (main.go:63) regenerates these headers for every API call since timestamps must be current (within milliseconds).

### YAML Auto-Update System

The server automatically downloads the latest API specification:

1. **On first run**: If `mcp-server.yaml` doesn't exist, downloads from GitHub
2. **Docker build**: Dockerfile always downloads latest version during image build
3. **Force update**: Set `MCP_FORCE_UPDATE=true` to always download on startup

This ensures the server always has the latest SwitchBot API definitions without code changes.

**Important**: `mcp-server.yaml` is gitignored since it's dynamically fetched.

### Tool Name Sanitization

The server automatically sanitizes tool names to comply with MCP naming conventions (`^[a-zA-Z0-9_-]{1,64}$`):

- Parentheses are converted: `PlugMini(US)` → `PlugMini_US`
- Invalid characters are replaced with underscores
- Names are truncated to 64 characters if necessary

This ensures compatibility with Claude Desktop and the MCP protocol.

### Dynamic Tool Registration

Instead of manually coding 183 tools, the server:

1. Downloads/reads [mcp-server.yaml](mcp-server.yaml) at startup
2. Parses tool definitions including name, description, input schema, and endpoint
3. For each tool, creates:
   - An `mcp.Tool` with JSON Schema-based input validation
   - A handler closure that captures the tool's endpoint configuration
4. Registers all tools with the MCP server using `server.AddTool()`

See [main.go:297-301](main.go#L297-L301) for the registration loop.

### Parameter Interpolation

Tool handlers support URL path and POST body parameter substitution:

- **Path parameters**: `{deviceId}` in `/devices/{deviceId}/status` is replaced with actual device ID
- **Body parameters**: `{parameter}` in POST body is replaced with user-provided values

See [main.go:137-172](main.go#L137-L172) for the interpolation logic.

## File Structure

- [main.go](main.go): Complete server implementation (single file by design)
- [mcp-server.yaml](mcp-server.yaml): SwitchBot API tool definitions (183 tools)
- [go.mod](go.mod): Go module dependencies
- [Dockerfile](Dockerfile): Multi-stage container build
- [k8s.yaml](k8s.yaml): Kubernetes deployment configuration
- [Makefile](Makefile): Development workflow automation

## Environment Variables

Required:
- `SWITCHBOT_TOKEN`: SwitchBot API access token
- `SWITCHBOT_SECRET`: Secret key for HMAC signature generation

Optional:
- `MCP_YAML_URL`: URL to download YAML specification (default: GitHub kta/switchbot-openapi)
- `MCP_YAML_PATH`: Explicit path to YAML file (default: auto-detect from current or executable directory)
- `MCP_FORCE_UPDATE`: Set to `"true"` to force download latest YAML on every startup

## Adding New Tools

Tools are defined in [mcp-server.yaml](mcp-server.yaml), not in code. To add a new tool:

1. Add entry to the YAML file following the existing pattern:
   ```yaml
   - name: myNewTool
     description: Description of what it does
     category: Device Category
     input:
       type: object
       properties:
         deviceId:
           type: string
           description: The device ID
       required:
         - deviceId
     endpoint:
       method: GET|POST
       path: /path/to/endpoint
       body:  # Only for POST
         command: commandName
         parameter: "{parameterName}"
   ```

2. Rebuild and restart the server - the tool will be automatically registered

No code changes needed unless you're modifying the core handler logic.

## MCP Protocol

This server uses stdio transport with JSON-RPC 2.0:
- Reads MCP requests from stdin
- Writes MCP responses to stdout
- Logs diagnostic messages to stderr

The MCP SDK ([github.com/modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk)) v1.2.0 handles protocol negotiation automatically.

## Common Pitfalls

1. **Network issues on first run**: Server needs internet access to download `mcp-server.yaml` on first startup
2. **Authentication errors**: Verify token/secret are correct and timestamps are synchronized
3. **Docker stdin**: Always use `docker run -i` for stdio-based MCP servers
4. **Schema validation**: Input parameters must match the JSON Schema defined in YAML
5. **Stale YAML**: If SwitchBot API changes, rebuild Docker image or set `MCP_FORCE_UPDATE=true`

## Testing Strategy

Since this is a dynamic server, test by:
1. Verifying tool count matches YAML (should be 183)
2. Calling `tools/list` via MCP protocol
3. Testing specific tools with the SwitchBot API (requires actual devices or mocks)

The server logs all tool registrations to stderr on startup.

## Kubernetes Architecture Note

In production, the server runs as a Kubernetes deployment accessed via `kubectl exec`. This approach:
- Centralizes credentials (stored as k8s Secrets)
- Provides network-level isolation
- Enables resource limits and monitoring
- Simplifies multi-user access control

Claude Desktop connects by executing `kubectl exec -i deployment/mcp-switchbot -- /app/mcp-switchbot`, which streams stdio over the Kubernetes API.

## References

- **SwitchBot API Spec**: https://github.com/kta/switchbot-openapi
- **MCP Protocol**: https://modelcontextprotocol.io/
- **Go SDK**: https://github.com/modelcontextprotocol/go-sdk
- **Original API Docs**: https://github.com/OpenWonderLabs/SwitchBotAPI
