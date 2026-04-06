# StillWorks

StillWorks is a lightweight, Unity Test Automation Manager. It monitors Unity releases, manages local Unity installations, and provides a dashboard to track unity package health.

## Project Structure

Stillworks uses a Go + Vue Monorepo architecture. The frontend is compiled into static assets and embedded directly into the Go binary using go:embed.

```text
stillworks/
├── backend/            # Go Logic
│   ├── database/       # SQLite & GORM Models
│   └── pipeline/       # Unity Logic, Watcher & Discord
├── frontend/           # Vue 3 Dashboard
│   ├── src/            # Components & Icons
│   ├── dist/           # Compiled Assets (after build)
│   └── package.json
├── main.go             # Entry Point & Embedding
├── go.mod              # Go Dependencies
├── run.ps1             # Windows Dev-Script
└── stillworks.db       # Local Database (auto-generated)
```

## Quick Start

We've simplified the setup process. You don't need to navigate through folders manually.

### Prerequisites
* [Go 1.26](https://go.dev/dl/)
* [Node.js & npm](https://nodejs.org/) (for frontend development)

### Development Workflow (Windows)
The root directory contains a `run.ps1` script to automate the monorepo build process:

1. **Frontend Build:** Compiles Vue 3 assets into the `/frontend/dist` directory.
2. **Go Embedding:** Bundles the static assets into the Go binary.
3. **Hot Start:** Executes `go run main.go` and launches the Dashboard in your default browser.

To use it just openn PowerShell in the root folder and run:

```powershell
./run.ps1
```
> **Note:** On first run, remember to execute `go mod tidy` in the root and `npm install` in the `/frontend` folder to fetch all dependencies.


## Production Build (Single Binary)

You can ship the entire app as a single executable file containing both the logic and the UI.

Build for Windows:
```powershell
go build -ldflags="-H windowsgui" -o stillworks.exe main.go
```


Build for Raspberry Pi (Linux ARM64):
```powershell
$env:GOOS="linux"; $env:GOARCH="arm64"; go build -o stillworks-pi main.go
```

## Features

* Unity Release Watcher: Real-time monitoring of Unity LTS releases via RSS
* Discord Integration: Instant notifications for new versions (configurable via UI)
* WebSocket Updates: The dashboard updates instantly when new data arrives
* Uses an auto-migrating SQLite database (stillworks.db)

## Tech Stack

* Backend: Golang, GORM (SQLite), Gorilla WebSockets
* Frontend: Vue 3, Vite, Tailwind CSS v4