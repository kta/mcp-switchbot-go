# SwitchBot MCP Server (Go)

[![CI](https://github.com/YOUR_USERNAME/mcp-switchbot-go/workflows/CI/badge.svg)](https://github.com/YOUR_USERNAME/mcp-switchbot-go/actions/workflows/ci.yml)
[![Release](https://github.com/YOUR_USERNAME/mcp-switchbot-go/workflows/Release/badge.svg)](https://github.com/YOUR_USERNAME/mcp-switchbot-go/actions/workflows/release.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/YOUR_USERNAME/mcp-switchbot-go)](https://goreportcard.com/report/github.com/YOUR_USERNAME/mcp-switchbot-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[Model Context Protocol (MCP)](https://modelcontextprotocol.io/) サーバーで、Claude DesktopからSwitchBotデバイスを操作できるようにします。

## 特徴

- **183個のツール**: SwitchBot API v1.1の全機能を網羅
- **動的ツール生成**: YAMLファイルから自動的にツールを生成
- **自動ツール名サニタイズ**: MCP命名規則に自動準拠（括弧などを変換）
- **自動更新**: 起動時/ビルド時に最新のAPI仕様を自動ダウンロード
- **HMAC-SHA256認証**: SwitchBot APIの認証を自動処理
- **ローカル/k8s対応**: Goバイナリ、Docker、Kubernetesで実行可能

## 必要な環境

- Go 1.23以上 (ローカル開発の場合)
- Docker (コンテナ実行の場合)
- Kubernetes (本番環境の場合)
- SwitchBot API トークンとシークレット

## SwitchBot API認証情報の取得

1. [SwitchBot公式サイト](https://www.switch-bot.com/)にアクセス
2. アプリで「プロフィール」→「設定」→「アプリバージョン」を10回タップして開発者モードを有効化
3. 「トークン」を取得して、`SWITCHBOT_TOKEN`と`SWITCHBOT_SECRET`として保存

詳細は[SwitchBot API Documentation](https://github.com/OpenWonderLabs/SwitchBotAPI#authentication)を参照。

## ローカルでの開発

### 1. 環境変数の設定

```bash
cp .env.example .env
# .envファイルを編集してトークンとシークレットを設定
```

### 2. ビルドと実行

```bash
# ビルド
make build

# 実行
export SWITCHBOT_TOKEN='your_token'
export SWITCHBOT_SECRET='your_secret'
./mcp-switchbot
```

または、環境変数を`.env`ファイルに設定している場合:

```bash
source .env
./mcp-switchbot
```

### 3. テスト

```bash
# ツール一覧を取得
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | \
  SWITCHBOT_TOKEN=xxx SWITCHBOT_SECRET=yyy ./mcp-switchbot
```

## Dockerでの実行

### ビルド

```bash
make docker-build
```

### 実行

```bash
# 環境変数を設定してから実行
export SWITCHBOT_TOKEN='your_token'
export SWITCHBOT_SECRET='your_secret'
make docker-run
```

または、docker-composeを使用:

```bash
# .envファイルに環境変数を設定してから
docker-compose up
```

## Kubernetesへのデプロイ

### 1. Secretの作成

```bash
kubectl create secret generic switchbot-keys \
  --from-literal=token='YOUR_TOKEN' \
  --from-literal=secret='YOUR_SECRET'
```

### 2. イメージのビルドとプッシュ

```bash
# イメージをビルド
docker build -t your-registry/mcp-switchbot:latest .

# レジストリにプッシュ
docker push your-registry/mcp-switchbot:latest
```

### 3. k8s.yamlを編集

`k8s.yaml`の`image:`を自分のレジストリのURLに変更します。

### 4. デプロイ

```bash
kubectl apply -f k8s.yaml
```

### 5. Claude Desktopの設定

`~/.config/claude/claude_desktop_config.json` (Linux/Mac) または `%APPDATA%\Claude\claude_desktop_config.json` (Windows):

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

## ローカルでClaude Desktopに接続

Kubernetesを使わずに、ローカルのバイナリを直接使用する場合:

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

## 利用可能なツール

このMCPサーバーは183個のツールを提供します。主なカテゴリ:

- **デバイス状態取得**: `getXxxStatus` (各デバイスの現在の状態を取得)
- **デバイス制御**: `Xxx_turnOn/turnOff` (電源ON/OFF)
- **パラメータ設定**: `Xxx_setBrightness`, `Xxx_setColorTemperature`など
- **シーン実行**: `executeScene` (登録済みシーンの実行)

全ツールのリストは[mcp-server.yaml](mcp-server.yaml)を参照。

## YAML仕様の自動更新

サーバーは起動時に`mcp-server.yaml`が存在しない場合、自動的に最新版をダウンロードします。

### 環境変数による制御

- `MCP_YAML_URL`: YAML仕様のダウンロードURL（デフォルト: SwitchBot公式リポジトリ）
- `MCP_FORCE_UPDATE`: `true`に設定すると、起動時に常に最新版を強制ダウンロード

```bash
# 起動時に強制的に最新版をダウンロード
MCP_FORCE_UPDATE=true ./mcp-switchbot
```

### 手動でのYAML更新

```bash
make update-yaml
```

## 開発

### CI/CDパイプライン

このプロジェクトはGitHub Actionsを使用した自動化されたCI/CDパイプラインを備えています:

- **継続的インテグレーション**: プルリクエストごとにLint、ビルド、テスト、セキュリティスキャンを実行
- **自動リリース**: タグをプッシュすると、マルチプラットフォームバイナリとDockerイメージを自動生成
- **依存関係更新**: Dependabotが週次で依存関係をチェック

ローカルでCIチェックを実行:
```bash
make ci  # Lint + Build + Test
```

### ツール数の確認

```bash
make count-tools
```

### 依存関係の更新

```bash
make deps
```

### コントリビューション

貢献したい方は[CONTRIBUTING.md](CONTRIBUTING.md)をご覧ください。

## アーキテクチャ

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

### 主要コンポーネント

1. **YAMLパーサー**: `mcp-server.yaml`からツール定義を読み込み
2. **動的ツール生成**: 183個のツールを実行時に生成
3. **HMAC-SHA256認証**: リクエストごとに署名を生成
4. **HTTP クライアント**: SwitchBot APIへのリクエストを処理

## トラブルシューティング

### Claude Desktopで"failed"と表示される

1. **デバッグログの確認**:
   ```bash
   tail -f /tmp/mcp-switchbot-debug.log
   ```

2. **手動でテスト**:
   ```bash
   cd /Users/spm/Documents/workspace/myspace/mcp-switchbot-go
   ./test-mcp.sh
   ```

3. **環境変数の確認**:
   Claude Desktop設定ファイルで`SWITCHBOT_TOKEN`と`SWITCHBOT_SECRET`が正しく設定されているか確認

4. **Claude Desktopログの確認**:
   - Mac: `~/Library/Logs/Claude/`
   - Windows: `%APPDATA%\Claude\logs\`

### エラー: "SWITCHBOT_TOKEN and SWITCHBOT_SECRET environment variables are required"

環境変数が設定されていません。Claude Desktop設定ファイル（`claude_desktop_config.json`）に以下を追加:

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

### エラー: "Failed to read mcp-server.yaml"

`mcp-server.yaml`ファイルが見つかりません。以下を試してください:

1. **環境変数で明示的にパスを指定**:
   ```json
   "env": {
     "SWITCHBOT_TOKEN": "xxx",
     "SWITCHBOT_SECRET": "yyy",
     "MCP_YAML_PATH": "/Users/spm/Documents/workspace/myspace/mcp-switchbot-go/mcp-server.yaml"
   }
   ```

2. **手動でダウンロード**:
   ```bash
   make update-yaml
   ```

### Dockerでstdinが動作しない

`docker run`に`-i`フラグを付けてください:

```bash
docker run -i --rm -e SWITCHBOT_TOKEN=xxx -e SWITCHBOT_SECRET=yyy mcp-switchbot:latest
```

## ライセンス

このプロジェクトはMITライセンスの下で公開されています。

## 関連リンク

- [Model Context Protocol](https://modelcontextprotocol.io/)
- [SwitchBot API Documentation](https://github.com/OpenWonderLabs/SwitchBotAPI)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [SwitchBot OpenAPI Specification](https://github.com/kta/switchbot-openapi)

Sources:
- [GitHub - modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk)
- [mcp package - Go Packages](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)
