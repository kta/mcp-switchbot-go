#!/bin/bash

# デバッグログファイル
LOG_FILE="/tmp/mcp-switchbot-debug.log"

# 環境変数をログに記録
echo "=== MCP SwitchBot Debug Log ===" >> "$LOG_FILE"
echo "Date: $(date)" >> "$LOG_FILE"
echo "SWITCHBOT_TOKEN: ${SWITCHBOT_TOKEN:0:20}..." >> "$LOG_FILE"
echo "SWITCHBOT_SECRET: ${SWITCHBOT_SECRET:0:10}..." >> "$LOG_FILE"
echo "MCP_YAML_URL: $MCP_YAML_URL" >> "$LOG_FILE"
echo "MCP_FORCE_UPDATE: $MCP_FORCE_UPDATE" >> "$LOG_FILE"
echo "Working Directory: $(pwd)" >> "$LOG_FILE"
echo "" >> "$LOG_FILE"

# サーバーの起動ログをファイルに記録しながら実行
/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot 2>> "$LOG_FILE"
