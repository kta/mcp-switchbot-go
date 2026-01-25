package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"
)

// JSON Schema type constants
const (
	schemaTypeString  = "string"
	schemaTypeInteger = "integer"
	schemaTypeNumber  = "number"
	schemaTypeBoolean = "boolean"
	schemaTypeObject  = "object"
)

// YAML構造体定義
type MCPServerSpec struct {
	Name        string       `yaml:"name"`
	Version     string       `yaml:"version"`
	Description string       `yaml:"description"`
	Server      ServerConfig `yaml:"server"`
	Tools       []Tool       `yaml:"tools"`
}

type ServerConfig struct {
	BaseURL string `yaml:"baseUrl"`
}

type Tool struct {
	Name        string      `yaml:"name"`
	Description string      `yaml:"description"`
	Category    string      `yaml:"category"`
	Input       InputSchema `yaml:"input"`
	Endpoint    Endpoint    `yaml:"endpoint"`
}

type InputSchema struct {
	Type       string              `yaml:"type"`
	Properties map[string]Property `yaml:"properties"`
	Required   []string            `yaml:"required"`
}

type Property struct {
	Type        string   `yaml:"type"`
	Description string   `yaml:"description"`
	Example     any      `yaml:"example"`
	Enum        []string `yaml:"enum"`
}

type Endpoint struct {
	Method string                 `yaml:"method"`
	Path   string                 `yaml:"path"`
	Body   map[string]interface{} `yaml:"body"`
}

// HMAC-SHA256署名を生成する関数
func getAuthHeaders(token, secret string) map[string]string {
	t := fmt.Sprintf("%d", time.Now().UnixMilli())
	nonce := uuid.New().String()
	data := token + t + nonce

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	sign := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return map[string]string{
		"Authorization": token,
		"sign":          sign,
		"nonce":         nonce,
		"t":             t,
		"Content-Type":  "application/json; charset=utf8",
	}
}

// YAML PropertyをJSONSchemaに変換
func propertyToJSONSchema(prop Property) *jsonschema.Schema {
	schema := &jsonschema.Schema{
		Description: prop.Description,
	}

	switch prop.Type {
	case schemaTypeString:
		schema.Type = schemaTypeString
	case schemaTypeInteger:
		schema.Type = schemaTypeInteger
	case schemaTypeNumber:
		schema.Type = schemaTypeNumber
	case schemaTypeBoolean:
		schema.Type = schemaTypeBoolean
	default:
		schema.Type = schemaTypeString
	}

	if len(prop.Enum) > 0 {
		schema.Enum = make([]any, len(prop.Enum))
		for i, v := range prop.Enum {
			schema.Enum[i] = v
		}
	}

	return schema
}

// buildURLPath builds URL path by replacing placeholders
func buildURLPath(basePath string, args map[string]interface{}) string {
	path := basePath
	for key, value := range args {
		placeholder := fmt.Sprintf("{%s}", key)
		path = strings.ReplaceAll(path, placeholder, fmt.Sprintf("%v", value))
	}
	return path
}

// buildRequestBody builds POST request body by replacing placeholders
func buildRequestBody(endpointBody map[string]interface{}, args map[string]interface{}) map[string]interface{} {
	body := make(map[string]interface{})
	for k, v := range endpointBody {
		if strVal, ok := v.(string); ok {
			if strings.HasPrefix(strVal, "{") && strings.HasSuffix(strVal, "}") {
				paramName := strings.Trim(strVal, "{}")
				if paramValue, exists := args[paramName]; exists {
					body[k] = paramValue
				} else {
					body[k] = strVal
				}
			} else {
				body[k] = v
			}
		} else {
			body[k] = v
		}
	}
	return body
}

// createHTTPRequest creates HTTP request based on method and parameters
func createHTTPRequest(method, url string, endpointBody map[string]interface{}, args map[string]interface{}) (*http.Request, error) {
	switch method {
	case "GET":
		return http.NewRequest("GET", url, nil)
	case "POST":
		body := buildRequestBody(endpointBody, args)
		bodyBytes, _ := json.Marshal(body)
		return http.NewRequest("POST", url, strings.NewReader(string(bodyBytes)))
	default:
		return nil, fmt.Errorf("unsupported HTTP method: %s", method)
	}
}

// executeRequest executes HTTP request with authentication headers
func executeRequest(req *http.Request, token, secret string) (*http.Response, error) {
	headers := getAuthHeaders(token, secret)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return http.DefaultClient.Do(req)
}

// 動的にツールハンドラーを生成する関数
func createToolHandler(baseURL string, tool Tool) mcp.ToolHandler {
	return func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		token := os.Getenv("SWITCHBOT_TOKEN")
		secret := os.Getenv("SWITCHBOT_SECRET")

		if token == "" || secret == "" {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "SWITCHBOT_TOKEN and SWITCHBOT_SECRET environment variables are required"},
				},
				IsError: true,
			}, nil
		}

		// パラメータの取得
		var args map[string]interface{}
		if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Failed to parse arguments: %v", err)},
				},
				IsError: true,
			}, nil
		}

		// URLパスの構築
		path := buildURLPath(tool.Endpoint.Path, args)
		url := baseURL + path

		// HTTPリクエストの作成
		req, err := createHTTPRequest(tool.Endpoint.Method, url, tool.Endpoint.Body, args)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Failed to create request: %v", err)},
				},
				IsError: true,
			}, nil
		}

		// リクエスト実行
		resp, err := executeRequest(req, token, secret)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Request failed: %v", err)},
				},
				IsError: true,
			}, nil
		}
		defer func() {
			_ = resp.Body.Close()
		}()

		// レスポンスの読み取り
		respBody, _ := io.ReadAll(resp.Body)

		if resp.StatusCode >= 400 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("API error (status %d): %s", resp.StatusCode, string(respBody))},
				},
				IsError: true,
			}, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(respBody)},
			},
		}, nil
	}
}

// MCPツールスキーマを生成する関数
func createMCPTool(tool Tool) *mcp.Tool {
	// InputSchemaの構築
	properties := make(map[string]*jsonschema.Schema)
	for propName, prop := range tool.Input.Properties {
		properties[propName] = propertyToJSONSchema(prop)
	}

	inputSchema := &jsonschema.Schema{
		Type:       "object",
		Properties: properties,
		Required:   tool.Input.Required,
	}

	return &mcp.Tool{
		Name:        tool.Name,
		Description: tool.Description,
		InputSchema: inputSchema,
	}
}

// YAMLファイルをダウンロードする関数
func downloadYAML(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download YAML: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download YAML: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write YAML file: %w", err)
	}

	return nil
}

func main() {
	yamlURL := os.Getenv("MCP_YAML_URL")
	if yamlURL == "" {
		yamlURL = "https://raw.githubusercontent.com/kta/switchbot-openapi/refs/heads/main/dist/mcp-server.yaml"
	}

	// YAMLファイルのパスを決定（カレントディレクトリまたは実行ファイルと同じディレクトリ）
	yamlPath := os.Getenv("MCP_YAML_PATH")
	if yamlPath == "" {
		// デフォルト: カレントディレクトリのmcp-server.yaml
		yamlPath = "mcp-server.yaml"

		// カレントディレクトリに存在しない場合、実行ファイルと同じディレクトリを確認
		if _, err := os.Stat(yamlPath); os.IsNotExist(err) {
			if execPath, err := os.Executable(); err == nil {
				execDir := filepath.Dir(execPath)
				altPath := filepath.Join(execDir, "mcp-server.yaml")
				if _, err := os.Stat(altPath); err == nil {
					yamlPath = altPath
					log.Printf("Using YAML from executable directory: %s", yamlPath)
				}
			}
		}
	}

	// YAMLファイルが存在しない場合、または強制更新フラグがある場合はダウンロード
	forceUpdate := os.Getenv("MCP_FORCE_UPDATE") == "true"
	if _, err := os.Stat(yamlPath); os.IsNotExist(err) || forceUpdate {
		log.Printf("Downloading YAML specification from %s...", yamlURL)
		if err := downloadYAML(yamlURL, yamlPath); err != nil {
			log.Fatalf("Failed to download YAML: %v", err)
		}
		log.Printf("YAML specification downloaded successfully")
	}

	// YAMLファイルの読み込み
	yamlFile, err := os.ReadFile(yamlPath)
	if err != nil {
		log.Fatalf("Failed to read mcp-server.yaml: %v", err)
	}

	var spec MCPServerSpec
	if err := yaml.Unmarshal(yamlFile, &spec); err != nil {
		log.Fatalf("Failed to parse YAML: %v", err)
	}

	// ツール名のサニタイズ（MCP命名規則に準拠: ^[a-zA-Z0-9_-]{1,64}$）
	for i := range spec.Tools {
		// 括弧を削除 (例: "PlugMini(US)" -> "PlugMini_US")
		sanitized := strings.ReplaceAll(spec.Tools[i].Name, "(", "_")
		sanitized = strings.ReplaceAll(sanitized, ")", "")
		// その他の無効な文字も削除
		sanitized = strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
				return r
			}
			return '_'
		}, sanitized)
		// 64文字に制限
		if len(sanitized) > 64 {
			sanitized = sanitized[:64]
		}
		spec.Tools[i].Name = sanitized
	}

	// MCPサーバーの初期化
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "switchbot-mcp",
		Version: spec.Version,
	}, nil)

	// 全ツールを動的に登録
	for _, tool := range spec.Tools {
		mcpTool := createMCPTool(tool)
		handler := createToolHandler(spec.Server.BaseURL, tool)
		server.AddTool(mcpTool, handler)
	}

	log.Printf("SwitchBot MCP Server started with %d tools\n", len(spec.Tools))

	// Stdioで実行
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
