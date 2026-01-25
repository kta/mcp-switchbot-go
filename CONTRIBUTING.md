# コントリビューションガイド

SwitchBot MCP Serverへの貢献に興味を持っていただき、ありがとうございます！

## 開発環境のセットアップ

1. リポジトリをフォーク
2. フォークをクローン
   ```bash
   git clone https://github.com/YOUR_USERNAME/mcp-switchbot-go.git
   cd mcp-switchbot-go
   ```
3. 依存関係をインストール
   ```bash
   make deps
   ```
4. ビルドして動作確認
   ```bash
   make build
   make test
   ```

## 開発フロー

1. **ブランチを作成**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **コードを変更**
   - コードスタイルに従う（`gofmt`準拠）
   - 必要に応じてドキュメントを更新

3. **テスト**
   ```bash
   make ci  # Lint + Build + Test
   ```

4. **コミット**
   ```bash
   git add .
   git commit -m "feat: add new feature"
   ```

   コミットメッセージは[Conventional Commits](https://www.conventionalcommits.org/)に従う:
   - `feat:` 新機能
   - `fix:` バグ修正
   - `docs:` ドキュメント更新
   - `refactor:` リファクタリング
   - `test:` テスト追加・修正
   - `chore:` その他の変更

5. **プッシュとPR作成**
   ```bash
   git push origin feature/your-feature-name
   ```
   GitHub上でPull Requestを作成

## コーディング規約

- **Goスタイルガイド**: [Effective Go](https://golang.org/doc/effective_go)に準拠
- **Linting**: `golangci-lint`を使用（`.golangci.yml`参照）
- **フォーマット**: `gofmt`でフォーマット
- **コメント**: 公開関数・型には必ずドキュメントコメントを追加

## Pull Request チェックリスト

- [ ] コードがビルドできる
- [ ] Lintエラーがない（`make lint`）
- [ ] フォーマットされている（`make fmt`）
- [ ] テストがパスする（`make test`）
- [ ] ドキュメントを更新（該当する場合）
- [ ] CHANGELOG.mdを更新（該当する場合）

## CIパイプライン

プルリクエストを作成すると、以下のチェックが自動実行されます:

1. **Lint**: コード品質チェック
2. **Build**: ビルド可能性確認
3. **Test**: スモークテスト
4. **Docker**: Dockerイメージビルド確認
5. **Security**: セキュリティスキャン

すべてのチェックがパスする必要があります。

## リリースプロセス

メンテナーがタグをプッシュすると、自動的にリリースが作成されます:

```bash
git tag v1.0.0
git push origin v1.0.0
```

これにより:
- マルチプラットフォームバイナリが生成
- GitHubリリースが作成
- Dockerイメージがプッシュ

## 質問やサポート

- **バグ報告**: [Issue](https://github.com/YOUR_USERNAME/mcp-switchbot-go/issues/new?template=bug_report.md)を作成
- **機能リクエスト**: [Issue](https://github.com/YOUR_USERNAME/mcp-switchbot-go/issues/new?template=feature_request.md)を作成
- **その他**: Discussionsで質問

## ライセンス

このプロジェクトに貢献することで、あなたのコントリビューションがMITライセンスの下でライセンスされることに同意したものとみなされます。
