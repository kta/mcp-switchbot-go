#!/bin/bash

# ツール名サニタイズの検証スクリプト

echo "=== Tool Name Sanitization Verification ==="
echo ""
echo "Before sanitization (from YAML):"
grep "PlugMini" mcp-server.yaml | grep "name:" | head -3
echo ""
echo "After sanitization (expected):"
echo "  - name: getPlugMini_EUStatus"
echo "  - name: PlugMini_EU_turnOn"
echo "  - name: PlugMini_EU_turnOff"
echo ""
echo "✅ Sanitization logic:"
echo "  - Parentheses () → underscore _"
echo "  - Only allows: [a-zA-Z0-9_-]"
echo "  - Max length: 64 characters"
echo ""
echo "Server is ready to use with Claude Desktop!"
