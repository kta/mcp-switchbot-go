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

# CI用コマンド
.PHONY: ci lint fmt vet

# CI全体を実行
ci: lint build test

# Lintチェック
lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not found. Installing..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

# フォーマットチェック
fmt:
	@test -z "$$(gofmt -l .)" || (echo "Code is not formatted. Run 'make fmt-fix'" && gofmt -l . && exit 1)

# フォーマット修正
fmt-fix:
	gofmt -w .

# Go vet
vet:
	go vet ./...

# テスト（基本的なスモークテスト）
test: build
	@echo "Running smoke test..."
	@export SWITCHBOT_TOKEN=test && export SWITCHBOT_SECRET=test && \
		./mcp-switchbot 2>&1 | tee test.log & \
		PID=$$! && sleep 2 && kill $$PID || true
	@if grep -q "SwitchBot MCP Server started with 183 tools" test.log; then \
		echo "✅ Smoke test passed"; \
		rm -f test.log; \
	else \
		echo "❌ Smoke test failed"; \
		cat test.log; \
		rm -f test.log; \
		exit 1; \
	fi
