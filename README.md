# SwitchBot MCP Server (Go)

[![CI](https://github.com/YOUR_USERNAME/mcp-switchbot-go/workflows/CI/badge.svg)](https://github.com/YOUR_USERNAME/mcp-switchbot-go/actions/workflows/ci.yml)
[![Release](https://github.com/YOUR_USERNAME/mcp-switchbot-go/workflows/Release/badge.svg)](https://github.com/YOUR_USERNAME/mcp-switchbot-go/actions/workflows/release.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/YOUR_USERNAME/mcp-switchbot-go)](https://goreportcard.com/report/github.com/YOUR_USERNAME/mcp-switchbot-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> [日本語版はこちら (Japanese version)](README.ja.md)

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that enables Claude Desktop to control SwitchBot devices.

## Features

- **183 Tools**: Complete coverage of SwitchBot API v1.1
- **Dynamic Tool Generation**: Automatically generates tools from YAML specification
- **Automatic Tool Name Sanitization**: Auto-complies with MCP naming conventions (converts parentheses, etc.)
- **Auto-Update**: Automatically downloads latest API specification on startup/build
- **HMAC-SHA256 Authentication**: Automatic handling of SwitchBot API authentication
- **Local/k8s Support**: Run as Go binary, Docker container, or Kubernetes deployment

## Requirements

- Go 1.23+ (for local development)
- Docker (for container execution)
- Kubernetes (for production deployment)
- SwitchBot API token and secret

## Getting SwitchBot API Credentials

1. Visit [SwitchBot Official Website](https://www.switch-bot.com/)
2. In the app, go to Profile → Settings → Tap "App Version" 10 times to enable developer mode
3. Get your "Token" and save it as `SWITCHBOT_TOKEN` and `SWITCHBOT_SECRET`

For details, see [SwitchBot API Documentation](https://github.com/OpenWonderLabs/SwitchBotAPI#authentication).

## Local Development

### 1. Set Environment Variables

```bash
cp .env.example .env
# Edit .env file to set your token and secret
```

### 2. Build and Run

```bash
# Build
make build

# Run
export SWITCHBOT_TOKEN='your_token'
export SWITCHBOT_SECRET='your_secret'
./mcp-switchbot
```

Or, if you've set environment variables in `.env` file:

```bash
source .env
./mcp-switchbot
```

### 3. Test

```bash
# Get list of tools
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | \
  SWITCHBOT_TOKEN=xxx SWITCHBOT_SECRET=yyy ./mcp-switchbot
```

## Running with Docker

### Build

```bash
make docker-build
```

### Run

```bash
# Set environment variables and run
export SWITCHBOT_TOKEN='your_token'
export SWITCHBOT_SECRET='your_secret'
make docker-run
```

Or, using docker-compose:

```bash
# Set environment variables in .env file first
docker-compose up
```

## Kubernetes Deployment

### 1. Create Secret

```bash
kubectl create secret generic switchbot-keys \
  --from-literal=token='YOUR_TOKEN' \
  --from-literal=secret='YOUR_SECRET'
```

### 2. Build and Push Image

```bash
# Build image
docker build -t your-registry/mcp-switchbot:latest .

# Push to registry
docker push your-registry/mcp-switchbot:latest
```

### 3. Edit k8s.yaml

Update the `image:` field in `k8s.yaml` with your registry URL.

### 4. Deploy

```bash
kubectl apply -f k8s.yaml
```

### 5. Configure Claude Desktop

`~/.config/claude/claude_desktop_config.json` (Linux/Mac) or `%APPDATA%\Claude\claude_desktop_config.json` (Windows):

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "kubectl",
      "args": [
        "exec",
        "-i",
        "deployment/mcp-switchbot",
        "--",
        "/app/mcp-switchbot"
      ]
    }
  }
}
```

## Local Connection to Claude Desktop

To use the local binary directly without Kubernetes:

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/path/to/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "your_token",
        "SWITCHBOT_SECRET": "your_secret"
      }
    }
  }
}
```

## Available Tools

This MCP server provides 183 tools. Main categories:

- **Device Status**: `getXxxStatus` (get current state of each device)
- **Device Control**: `Xxx_turnOn/turnOff` (power ON/OFF)
- **Parameter Settings**: `Xxx_setBrightness`, `Xxx_setColorTemperature`, etc.
- **Scene Execution**: `executeScene` (execute registered scenes)

For a complete list of tools, see [mcp-server.yaml](mcp-server.yaml).

## Automatic YAML Specification Update

The server automatically downloads the latest version if `mcp-server.yaml` doesn't exist on startup.

### Control via Environment Variables

- `MCP_YAML_URL`: Download URL for YAML specification (default: Official SwitchBot repository)
- `MCP_FORCE_UPDATE`: Set to `true` to force download latest version on every startup

```bash
# Force download latest version on startup
MCP_FORCE_UPDATE=true ./mcp-switchbot
```

### Manual YAML Update

```bash
make update-yaml
```

## Development

### CI/CD Pipeline

This project includes automated CI/CD pipelines using GitHub Actions:

- **Continuous Integration**: Runs lint, build, test, and security scans on every pull request
- **Automatic Release**: Automatically generates multi-platform binaries and Docker images when tags are pushed
- **Dependency Updates**: Dependabot checks dependencies weekly

Run CI checks locally:
```bash
make ci  # Lint + Build + Test
```

### Check Tool Count

```bash
make count-tools
```

### Update Dependencies

```bash
make deps
```

### Contributing

For contributors, please see [CONTRIBUTING.md](CONTRIBUTING.md).

## Architecture

```
┌─────────────────┐
│ Claude Desktop  │
└────────┬────────┘
         │ stdio (JSON-RPC)
         │
┌────────▼────────┐
│  MCP Server     │
│  (Go)           │
│                 │
│  - YAML Parser  │
│  - Tool Gen     │
│  - HMAC Auth    │
└────────┬────────┘
         │ HTTPS
         │
┌────────▼────────┐
│  SwitchBot API  │
│  v1.1           │
└─────────────────┘
```

### Key Components

1. **YAML Parser**: Loads tool definitions from `mcp-server.yaml`
2. **Dynamic Tool Generation**: Generates 183 tools at runtime
3. **HMAC-SHA256 Authentication**: Generates signatures for each request
4. **HTTP Client**: Handles requests to SwitchBot API

## Troubleshooting

### Claude Desktop shows "failed"

1. **Check debug logs**:
   ```bash
   tail -f /tmp/mcp-switchbot-debug.log
   ```

2. **Test manually**:
   ```bash
   cd /Users/spm/Documents/workspace/myspace/mcp-switchbot-go
   ./test-mcp.sh
   ```

3. **Verify environment variables**:
   Ensure `SWITCHBOT_TOKEN` and `SWITCHBOT_SECRET` are correctly set in Claude Desktop config file

4. **Check Claude Desktop logs**:
   - Mac: `~/Library/Logs/Claude/`
   - Windows: `%APPDATA%\Claude\logs\`

### Error: "SWITCHBOT_TOKEN and SWITCHBOT_SECRET environment variables are required"

Environment variables are not set. Add the following to your Claude Desktop config file (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/path/to/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "your_token_here",
        "SWITCHBOT_SECRET": "your_secret_here"
      }
    }
  }
}
```

### Error: "Failed to read mcp-server.yaml"

`mcp-server.yaml` file not found. Try:

1. **Explicitly specify path via environment variable**:
   ```json
   "env": {
     "SWITCHBOT_TOKEN": "xxx",
     "SWITCHBOT_SECRET": "yyy",
     "MCP_YAML_PATH": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-server.yaml"
   }
   ```

2. **Download manually**:
   ```bash
   make update-yaml
   ```

### Docker stdin not working

Add the `-i` flag to `docker run`:

```bash
docker run -i --rm -e SWITCHBOT_TOKEN=xxx -e SWITCHBOT_SECRET=yyy mcp-switchbot:latest
```

## License

This project is released under the MIT License.

## Related Links

- [Model Context Protocol](https://modelcontextprotocol.io/)
- [SwitchBot API Documentation](https://github.com/OpenWonderLabs/SwitchBotAPI)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [SwitchBot OpenAPI Specification](https://github.com/kta/switchbot-openapi)

Sources:
- [GitHub - modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk)
- [mcp package - Go Packages](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)
