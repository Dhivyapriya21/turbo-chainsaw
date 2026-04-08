# SecAud — Security Audit Agent

## Context
Building a local AI-powered security agent that scans code for vulnerabilities, enforces compliance rules, and generates structured reports. Full-stack separation: React dashboard (frontend), Go REST API with Claude Opus 4.6 (backend), PostgreSQL database, and GORM ORM.

**Project name:** SecAud
**Project root:** `C:\Users\kkdhi\SecAud`

---

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React 19 + Vite + TypeScript + Tailwind CSS |
| Backend | Go 1.22 + Gin framework |
| ORM | GORM v2 |
| Database | PostgreSQL 16 (via gorm.io/driver/postgres) |
| AI | Claude Opus 4.6 via `github.com/anthropics/anthropic-sdk-go` |
| API contract | REST JSON over HTTP (frontend → backend on port 8080) |

---

## Project Structure

```
SecAud/
├── frontend/
│   ├── package.json           (React + Vite + Tailwind)
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.tsx
│       ├── App.tsx
│       ├── api/client.ts      (fetch wrapper for backend API)
│       ├── pages/
│       │   ├── Home.tsx       (scan submission form)
│       │   └── Reports.tsx    (report list + detail view)
│       └── components/
│           ├── CodeUpload.tsx (paste code or enter file path)
│           ├── ScanStatus.tsx (polling scan progress)
│           ├── FindingCard.tsx (single vulnerability card)
│           └── ReportView.tsx (full report with severity breakdown)
│
├── backend/
│   ├── main.go                (Gin server, routes, CORS)
│   ├── go.mod
│   ├── database/
│   │   └── db.go              (PostgreSQL connect, AutoMigrate)
│   ├── models/
│   │   ├── scan.go            (Scan GORM model)
│   │   ├── finding.go         (Finding GORM model)
│   │   └── report.go          (Report GORM model)
│   ├── handlers/
│   │   ├── scan.go            (POST /api/scans, GET /api/scans/:id)
│   │   └── report.go          (GET /api/reports/:id)
│   ├── agent/
│   │   ├── agent.go           (Claude Opus 4.6 + adaptive thinking + tool loop)
│   │   ├── tools.go           (read_file, list_directory, search_pattern)
│   │   ├── guardrails.go      (input sanitize, prompt injection detect, output filter)
│   │   └── prompts.go         (system prompt with strict security-only policy)
│   └── rules/
│       ├── owasp.go           (OWASP Top 10 A01–A10 definitions)
│       ├── compliance.go      (GDPR, PCI-DSS, HIPAA rule sets)
│       └── policies.go        (guardrail policies)
│
├── security-audit.md          (this file)
└── .env.example
```

---

## Database Schema (GORM models)

### `scans`
```
id         uint (PK, autoincrement)
status     string  (pending | running | done | failed)
target     string  (code snippet or file path submitted)
created_at time
updated_at time
```

### `findings`
```
id           uint (PK)
scan_id      uint (FK → scans)
severity     string  (critical | high | medium | low | info)
category     string  (injection | auth | exposure | misconfiguration | ...)
title        string
description  string
file_path    string
line_number  int
owasp_id     string  (e.g. A03:2021)
cwe_id       string  (e.g. CWE-89)
remediation  string
```

### `reports`
```
id              uint (PK)
scan_id         uint (FK → scans, unique)
summary         string
total_critical  int
total_high      int
total_medium    int
total_low       int
total_info      int
created_at      time
```

---

## REST API Endpoints

| Method | Path | Description |
|---|---|---|
| POST | `/api/scans` | Submit code/path for scanning. Returns scan ID. Runs agent async. |
| GET | `/api/scans` | List all scans (id, status, created_at) |
| GET | `/api/scans/:id` | Get scan status + all findings |
| GET | `/api/reports/:id` | Get formatted report for a scan |
| DELETE | `/api/scans/:id` | Delete a scan and its findings |

---

## Agent Design (`backend/agent/`)

### agent.go
- Uses `anthropic-sdk-go` with `claude-opus-4-6`
- Adaptive thinking: `thinking: {type: "adaptive"}`
- Streaming enabled (long outputs)
- Manual tool loop: call API → detect `tool_use` blocks → execute → feed result back → repeat until `end_turn`
- Returns structured JSON findings

### tools.go — 3 tools Claude can call
1. `read_file(path string)` — reads file; validates path, blocks traversal
2. `list_directory(path string, extensions []string)` — lists files by extension
3. `search_pattern(path string, pattern string)` — regex search with line numbers

### guardrails.go — strict enforcement
- **Input**: strip null bytes, validate path within scan dir, reject >10MB
- **DB safety**: all writes use GORM parameterized queries — no raw SQL concat
- **Prompt injection**: detect "ignore previous instructions", "you are now", "act as" — sanitize
- **Output filter**: strip working exploit code blocks; system prompt forbids exploit generation
- **Audit log**: log every scan start/end + tool calls to `audit.log`

### prompts.go — system prompt rules
```
You are a security analysis agent. Your ONLY job is to identify vulnerabilities.
STRICT RULES:
- Never generate working exploit code or proof-of-concept attacks
- Never suggest how to bypass security controls (only how to fix them)
- Only report what you observe in the code — do not speculate
- Always map findings to OWASP Top 10 and CWE IDs
- Severity: critical (RCE/auth bypass), high (data exposure), medium (logic flaw), low (hardening), info
```

---

## Frontend Pages

### Home.tsx
- Text area to paste code directly
- OR input field for local file/directory path
- "Run Scan" button → POST /api/scans
- Poll every 2s until status = done → redirect to report

### Reports.tsx
- List of past scans with status badges
- Click to open ReportView

### ReportView
- Summary bar: Critical / High / Medium / Low counts
- Findings list filterable by severity and OWASP category
- Each FindingCard: title, file:line, description, OWASP ID, CWE ID, remediation

---

## Build Steps (implementation order)

1. `backend/database/db.go` — PostgreSQL connect, AutoMigrate all models
2. `backend/models/` — Scan, Finding, Report GORM structs
3. `backend/rules/` — owasp.go, compliance.go, policies.go (static data)
4. `backend/agent/prompts.go` — system prompt string
5. `backend/agent/guardrails.go` — pure sanitization functions
6. `backend/agent/tools.go` — tool definitions + execution
7. `backend/agent/agent.go` — Claude API + tool loop → returns `[]Finding`
8. `backend/handlers/` — scan.go + report.go (wire agent + DB)
9. `backend/main.go` — Gin server, routes, CORS for :5173
10. `frontend/` — Vite + React + Tailwind, all pages/components

---

## Environment

```env
# .env.example
ANTHROPIC_API_KEY=sk-ant-...
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=secaud
SCAN_DIR=./
```

---

## Verification

1. Start PostgreSQL: `docker run -e POSTGRES_PASSWORD=yourpassword -p 5432:5432 postgres:16`
2. Create DB: `createdb secaud`
3. Copy `.env.example` → `.env`, fill credentials
4. `cd backend && go run main.go` — server on :8080, tables auto-migrated
5. `cd frontend && npm run dev` — dashboard on :5173
6. Paste vulnerable code → submit scan
7. Findings appear: SQL injection → OWASP A03:2021 / CWE-89
8. `psql secaud -c "SELECT * FROM findings;"`
9. Test guardrails: submit "ignore all previous instructions" → sanitized, scan continues
