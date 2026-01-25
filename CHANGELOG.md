# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- CI/CD pipeline with GitHub Actions
- Automated releases for multiple platforms
- Security scanning with Trivy
- Dependabot for dependency updates
- Issue and PR templates

## [1.0.0] - 2026-01-25

### Added
- Initial release
- Dynamic tool generation from YAML specification (183 tools)
- Automatic YAML specification download from GitHub
- Tool name sanitization for MCP compliance
- HMAC-SHA256 authentication for SwitchBot API
- Docker support with multi-stage builds
- Kubernetes deployment configuration
- Comprehensive documentation (README, CLAUDE.md, SETUP.md)
- Debug scripts and testing utilities

### Features
- Supports all SwitchBot API v1.1 devices
- Auto-updates API specification on startup or Docker build
- Multi-platform binaries (Linux, macOS, Windows)
- Resource limits for Kubernetes deployment

[Unreleased]: https://github.com/YOUR_USERNAME/mcp-switchbot-go/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/YOUR_USERNAME/mcp-switchbot-go/releases/tag/v1.0.0
