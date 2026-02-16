# ビルドステージ
FROM golang:1.26-alpine AS builder

# curlのインストール
RUN apk add --no-cache curl

WORKDIR /build

# 依存関係のダウンロード
COPY go.mod go.sum ./
RUN go mod download

# ソースコードのコピー
COPY . .

# 最新のYAML仕様をダウンロード
RUN curl -s https://raw.githubusercontent.com/kta/switchbot-openapi/refs/heads/main/dist/mcp-server.yaml -o mcp-server.yaml

# バイナリのビルド
RUN CGO_ENABLED=0 GOOS=linux go build -o mcp-switchbot .

# 実行ステージ
FROM alpine:latest

WORKDIR /app

# 必要なファイルのコピー
COPY --from=builder /build/mcp-switchbot /app/
COPY --from=builder /build/mcp-server.yaml /app/

# 非rootユーザーで実行
RUN addgroup -g 1000 mcpuser && \
    adduser -D -u 1000 -G mcpuser mcpuser && \
    chown -R mcpuser:mcpuser /app

USER mcpuser

# stdinからの入力を受け付ける
ENTRYPOINT ["/app/mcp-switchbot"]
