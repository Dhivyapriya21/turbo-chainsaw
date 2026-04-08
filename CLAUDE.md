# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this project is

SecAud is an AI-powered security audit tool. Users paste code or provide a file/directory path; the backend runs a Claude Opus 4.6 agent that reads files, searches for patterns, and produces structured vulnerability findings mapped to OWASP Top 10 and CWE IDs. Results are stored in PostgreSQL and displayed in a React dashboard.

## Commands

### Backend (Go)

```bash
cd backend
go run main.go          # start server on :8080 (reads ../.env)
go build ./...          # compile check
go test ./...           # run all tests
go test ./agent/...     # run tests in a specific package
```

### Frontend (React + TypeScript + Vite + Tailwind)

```bash
cd frontend
npm install
npm run dev             # dev server on :5173
npm run build           # tsc + vite build
npm run preview         # preview production build
```

### Starting dependencies

```bash
# PostgreSQL via Docker
docker run -e POSTGRES_PASSWORD=yourpassword -p 5432:5432 postgres:16

# Create the database (first time only)
createdb secaud
```

### Environment setup

```bash
cp .env.example .env    # fill in ANTHROPIC_API_KEY, DB_PASSWORD, etc.
```

## Architecture

### Request flow

1. User submits code/path via `frontend/src/pages/Home.tsx`
2. `frontend/src/api/client.ts` POSTs to `/api/scans`
3. `backend/handlers/scan.go` creates a `Scan` row (status=pending) and spawns a goroutine
4. The goroutine calls `agent.RunScan()` which drives the Claude tool-use loop
5. Claude calls `read_file`, `list_directory`, or `search_pattern` tools (defined in `backend/agent/tools.go`) iteratively until `end_turn`
6. Output is parsed into `[]Finding` structs, written to DB, scan status set to `done`
7. Frontend polls `GET /api/scans/:id` every 2s until done, then fetches the report

### Backend packages

| Package | Role |
|---|---|
| `main.go` | Gin server, routes, CORS (allows `http://localhost:5173`) |
| `database/db.go` | PostgreSQL connect via `godotenv` + GORM `AutoMigrate` |
| `models/` | GORM models: `Scan`, `Finding`, `Report` |
| `handlers/` | HTTP handlers wiring agent + DB |
| `agent/agent.go` | Claude API client, adaptive thinking, manual tool loop |
| `agent/tools.go` | Tool definitions + execution (`read_file`, `list_directory`, `search_pattern`) |
| `agent/guardrails.go` | Input sanitization, prompt injection detection, output filtering, audit logging |
| `agent/prompts.go` | System prompt — strict security-only policy |
| `rules/` | Static rule sets: OWASP Top 10 (A01–A10), GDPR/PCI-DSS/HIPAA compliance, guardrail policies |

### Agent design details

- Model: `anthropic.ModelClaudeOpus4_6` with `ThinkingConfigAdaptiveParam` (extended thinking)
- Tool loop in `agent.go`: calls API → checks `StopReason` → if `tool_use`, executes tools and feeds results back → repeats until `end_turn`
- Output parsing: `parseFindings()` extracts the first `[...]` JSON block from Claude's text output
- Every scan start/end and tool call is appended to `audit.log` in the working directory

### Guardrails (enforced in `guardrails.go`)

- Path traversal blocked — all file access must stay within `SCAN_DIR`
- Input size capped at 10 MB
- Prompt injection patterns (`ignore previous instructions`, `you are now`, `act as`) are detected and stripped before sending to Claude
- Working exploit code blocks are stripped from Claude's output

### Frontend structure

- `src/api/client.ts` — typed fetch wrapper; all API types (`Scan`, `Finding`, `Report`) are defined here
- `src/pages/Home.tsx` — scan submission form + polling loop
- `src/pages/Reports.tsx` — past scans list
- `src/components/ReportView.tsx` — severity summary + filterable findings list
- `src/components/FindingCard.tsx` — individual finding: title, file:line, OWASP ID, CWE ID, remediation

### Environment variables (`.env` at repo root)

| Variable | Purpose |
|---|---|
| `ANTHROPIC_API_KEY` | Required for Claude API calls |
| `PORT` | Backend port (default `8080`) |
| `DB_HOST/PORT/USER/PASSWORD/NAME` | PostgreSQL connection |
| `SCAN_DIR` | Root directory the agent is allowed to read (default `./`) |
| `GIN_MODE` | Set to `release` for production |

The `.env` file is loaded from `../` relative to the `backend/` directory (`godotenv.Load("../.env")`).
