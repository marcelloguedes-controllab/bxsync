# Bitrix24 to GitHub Issue Middleware

This Go API acts as a middleware to synchronize tasks from a Bitrix24 project with GitHub Issues.

## Features
- GitHub Issue creation when Bitrix24 task is created/updated.
- GitHub Issue status sync to Bitrix24 (configurable).
- Webhook signature verification for GitHub.
- Easy configuration via environment variables.

## Getting Started

### 1. Prerequisites
- Go 1.21+ (if running locally)
- A Bitrix24 account with Webhook access.
- A GitHub Personal Access Token (PAT) or App.

### 2. Configuration
Copy `.env.example` to `.env` and fill in your details:
```bash
cp .env.example .env
```
- `GITHUB_TOKEN`: Your GitHub PAT with `repo` scope.
- `BITRIX24_DOMAIN`: e.g., `yourorg.bitrix24.com`.
- `BITRIX24_WEBHOOK_CODE`: The secret code from your Bitrix24 webhook (e.g., `v7u1...`).
- `BITRIX24_RESPONSAVEL_COMITE_ID`: The ID of the user who created the Bitrix24 webhook.
- `BITRIX24_COMITE_PROJECT_ID`: The ID of the Bitrix24 group/project to sync.

### 3. Installation
If you have Go installed, run:
```bash
go mod init github.com/marceloguedes/bxsync
go get github.com/google/go-github/v60
go get golang.org/x/oauth2
go get github.com/joho/godotenv
go build -o bxsync.exe
```

### 4. Running the Server
```bash

.\bxsync.exe
```

### 5. Webhook Setup
- **Bitrix24**: Add a webhook for Task events (ONTASKADD, ONTASKUPDATE) pointing to `https://your-domain.com/webhooks/bitrix`.
- **GitHub**: Add a webhook for Issue events pointing to `https://your-domain.com/webhooks/github`.

## Sync Logic
The current implementation creates a GitHub issue labeled `bitrix24-synced` whenever a task is received from Bitrix24. For a production environment, it is highly recommended to store a mapping between Bitrix Task IDs and GitHub Issue Numbers in a database (like SQLite or PostgreSQL) to allow two-way updates.

## Project Structure
- `main.go`: Application entry point.
- `bitrix/`: Client and handlers for Bitrix24.
- `github/`: Client and handlers for GitHub.
- `sync/`: Business logic for synchronization.
- `config/`: Environment-based configuration.
