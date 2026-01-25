#!/bin/bash

# MCPサーバーのテストスクリプト

export SWITCHBOT_TOKEN="6a2311cfc9b5b83a2b6aa7848e9a71be8901358d46517f2f69ba5497d8db1def425b78377e995fef6f866d9d7b33003d"
export SWITCHBOT_SECRET="4fddf14da0c39db3de71d086826f348f"

echo "Testing MCP Server..."
echo ""

# initializeリクエスト
echo "1. Testing initialize..."
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test-client","version":"1.0.0"}}}' | \
  ./mcp-switchbot 2>&1 | tee /tmp/mcp-init-response.txt

echo ""
echo "Response saved to /tmp/mcp-init-response.txt"
echo ""
echo "To use with Claude Desktop, update your config to:"
echo '{
  "mcpServers": {
    "switchbot": {
      "command": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "6a2311cfc9b5b83a2b6aa7848e9a71be8901358d46517f2f69ba5497d8db1def425b78377e995fef6f866d9d7b33003d",
        "SWITCHBOT_SECRET": "4fddf14da0c39db3de71d086826f348f"
      }
    }
  }
}'
