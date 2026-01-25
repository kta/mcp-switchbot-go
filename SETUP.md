# Claude Desktop セットアップガイド

このガイドでは、SwitchBot MCP ServerをClaude Desktopと統合する方法を説明します。

## 前提条件

1. Claude Desktopがインストールされていること
2. SwitchBot API トークンとシークレットを取得済み
3. このリポジトリをクローンし、ビルド済み

## セットアップ手順

### 1. バイナリのビルド

```bash
cd /Users/spm/Documents/workspace/myspace/mcp-switchbot-go
make build
```

### 2. Claude Desktop設定ファイルの編集

設定ファイルの場所:
- **Mac**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

設定ファイルに以下を追加:

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "your_token_here",
        "SWITCHBOT_SECRET": "your_secret_here"
      }
    }
  }
}
```

**注意**: `command`のパスは絶対パスで指定してください。

### 3. Claude Desktopを再起動

設定を反映するため、Claude Desktopを完全に終了して再起動します。

### 4. 動作確認

Claude Desktopで以下のように入力して、ツールが利用可能か確認:

```
SwitchBotデバイスの一覧を取得してください
```

## オプション設定

### デバッグモードを有効化

デバッグログを記録する場合:

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot-debug.sh",
      "env": {
        "SWITCHBOT_TOKEN": "your_token_here",
        "SWITCHBOT_SECRET": "your_secret_here"
      }
    }
  }
}
```

ログファイル: `/tmp/mcp-switchbot-debug.log`

### YAML仕様の自動更新

起動時に常に最新のAPI仕様を取得:

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "your_token_here",
        "SWITCHBOT_SECRET": "your_secret_here",
        "MCP_FORCE_UPDATE": "true"
      }
    }
  }
}
```

### カスタムYAMLパス

特定のYAMLファイルを使用:

```json
{
  "mcpServers": {
    "switchbot": {
      "command": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-switchbot",
      "env": {
        "SWITCHBOT_TOKEN": "your_token_here",
        "SWITCHBOT_SECRET": "your_secret_here",
        "MCP_YAML_PATH": "/path/to/custom/mcp-server.yaml"
      }
    }
  }
}
```

## トラブルシューティング

### MCPサーバーが起動しない

1. **手動テスト**:
   ```bash
   cd /Users/spm/Documents/workspace/myspace/mcp-switchbot-go
   ./test-mcp.sh
   ```

2. **バイナリの実行権限を確認**:
   ```bash
   ls -la mcp-switchbot
   chmod +x mcp-switchbot
   ```

3. **Claude Desktopログを確認**:
   ```bash
   tail -f ~/Library/Logs/Claude/mcp*.log
   ```

### "failed" エラーが表示される

1. 環境変数が正しく設定されているか確認
2. YAMLファイルが存在するか確認:
   ```bash
   ls -la mcp-server.yaml
   ```
3. デバッグスクリプトを使用してログを確認:
   ```bash
   tail -f /tmp/mcp-switchbot-debug.log
   ```

### ツールが表示されない

1. Claude Desktopを完全に再起動
2. 設定ファイルのJSONフォーマットが正しいか確認
3. コマンドパスが絶対パスで正しいか確認

## 使用例

Claude Desktopで以下のような操作が可能になります:

- 「SwitchBotデバイスの一覧を取得して」
- 「リビングのエアコンをオンにして」
- 「カーテンを開けて」
- 「温度センサーの現在の値を教えて」

## さらなるカスタマイズ

詳細なカスタマイズについては、以下のドキュメントを参照:

- [README.md](README.md) - 使用方法と基本設定
- [CLAUDE.md](CLAUDE.md) - アーキテクチャと開発ガイド
