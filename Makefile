.PHONY: build run clean docker-build docker-run test

# ローカルビルド
build:
	go build -o mcp-switchbot .

# ローカル実行
run: build
	./mcp-switchbot

# クリーンアップ
clean:
	rm -f mcp-switchbot

# Dockerビルド
docker-build:
	docker build -t mcp-switchbot:latest .

# Docker実行 (テスト用)
docker-run:
	docker run -i --rm \
		-e SWITCHBOT_TOKEN=$${SWITCHBOT_TOKEN} \
		-e SWITCHBOT_SECRET=$${SWITCHBOT_SECRET} \
		mcp-switchbot:latest

# Docker Compose実行
docker-compose-up:
	docker-compose up --build

# YAMLファイルの更新
update-yaml:
	curl -s https://raw.githubusercontent.com/kta/switchbot-openapi/refs/heads/main/dist/mcp-server.yaml -o mcp-server.yaml

# 依存関係の更新
deps:
	go mod tidy
	go mod download

# ツール数のカウント
count-tools:
	@grep "^  - name:" mcp-server.yaml | wc -l | xargs echo "Total tools:"
