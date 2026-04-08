# SecAud — End-to-End Flow & Architecture

---

## 1. System Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                          BROWSER                                     │
│                                                                      │
│  ┌──────────┐   ┌──────────────┐   ┌────────────┐  ┌────────────┐  │
│  │ CodeUpload│   │  ScanStatus  │   │ ReportView │  │FindingCard │  │
│  └────┬─────┘   └──────┬───────┘   └─────┬──────┘  └─────┬──────┘  │
│       │                │                  │               │          │
│  ┌────▼────────────────▼──────────────────▼───────────────▼──────┐  │
│  │                    Home.tsx / Reports.tsx                      │  │
│  └───────────────────────────┬───────────────────────────────────┘  │
│                               │ fetch()                              │
│  ┌────────────────────────────▼──────────────────────────────────┐  │
│  │                      api/client.ts                             │  │
│  │   createScan · getScan · listScans · getReport · deleteScan   │  │
│  └────────────────────────────┬──────────────────────────────────┘  │
└───────────────────────────────┼─────────────────────────────────────┘
                                │ HTTP/JSON  (:8080)
┌───────────────────────────────▼─────────────────────────────────────┐
│                         GO BACKEND (Gin)                             │
│                                                                      │
│  ┌───────────────────────────────────────────────────────────────┐  │
│  │                      main.go (router)                         │  │
│  │  POST /api/scans  GET /api/scans  GET /api/scans/:id          │  │
│  │  DELETE /api/scans/:id            GET /api/reports/:id        │  │
│  └───────────┬───────────────────────────────────┬───────────────┘  │
│              │                                   │                   │
│  ┌───────────▼──────────┐           ┌────────────▼───────────────┐  │
│  │  handlers/scan.go    │           │   handlers/report.go       │  │
│  │  CreateScan          │           │   GetReport                │  │
│  │  GetScan             │           └────────────────────────────┘  │
│  │  ListScans           │                                            │
│  │  DeleteScan          │                                            │
│  └───────────┬──────────┘                                           │
│              │ goroutine                                             │
│  ┌───────────▼──────────────────────────────────────────────────┐   │
│  │                    agent/agent.go                            │   │
│  │                                                              │   │
│  │  ValidateScanTarget → DetectPromptInjection → SanitizeInput  │   │
│  │         │                                                    │   │
│  │         ▼                                                    │   │
│  │  BuildSystemPrompt (prompts.go)                              │   │
│  │         │                                                    │   │
│  │         ▼                                                    │   │
│  │  ┌─────────────────────────────────────────────────────┐    │   │
│  │  │           Claude Opus 4.6 Tool Loop                 │    │   │
│  │  │  NewStreaming → Accumulate → check StopReason        │    │   │
│  │  │       │                                             │    │   │
│  │  │   tool_use? ──► ExecuteTool (tools.go)              │    │   │
│  │  │       │              read_file                      │    │   │
│  │  │       │              list_directory                 │    │   │
│  │  │       │              search_pattern                 │    │   │
│  │  │       └──────────────────────────────────►loop      │    │   │
│  │  │                                                     │    │   │
│  │  │   end_turn? ──► FilterOutput → parseFindings        │    │   │
│  │  └─────────────────────────────────────────────────────┘    │   │
│  └───────────────────────────────────────────────────────────────┘  │
│                                                                      │
│  ┌───────────────────────────────────────────────────────────────┐  │
│  │               database/db.go (GORM)                           │  │
│  │         SQLite (dev)  │  PostgreSQL (prod)                    │  │
│  │    scans · findings · reports  (AutoMigrate)                  │  │
│  └───────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────────────┐
│                    ANTHROPIC API                                      │
│              claude-opus-4-6  (adaptive thinking)                    │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 2. End-to-End Request Flow

```
User (Browser)              Frontend               Backend               Claude API
     │                          │                      │                      │
     │  Paste code / path       │                      │                      │
     │─────────────────────────►│                      │                      │
     │                          │  POST /api/scans      │                      │
     │                          │  { target: "..." }    │                      │
     │                          │─────────────────────►│                      │
     │                          │                      │ ValidateScanTarget    │
     │                          │                      │ (null bytes, size,    │
     │                          │                      │  path traversal)      │
     │                          │                      │                      │
     │                          │                      │ INSERT scan (pending) │
     │                          │                      │                      │
     │                          │  { id: 42, status:   │                      │
     │                          │    "pending" }        │                      │
     │                          │◄─────────────────────│                      │
     │                          │                      │                      │
     │                          │          ┌───────────┘                      │
     │                          │          │ goroutine: runScanAsync()         │
     │                          │          │ UPDATE scan → "running"           │
     │                          │          │                                   │
     │                          │          │ DetectPromptInjection             │
     │                          │          │ SanitizeInput                     │
     │                          │          │ BuildSystemPrompt                 │
     │                          │          │                                   │
     │  Poll GET /api/scans/42  │          │ NewStreaming(ctx, params) ───────►│
     │─────────────────────────►│          │                                   │
     │                          │──────────►  { status: "running" }           │
     │◄─────────────────────────│          │                                   │
     │  (poll every 2s...)       │          │◄── stream events (SSE) ──────────│
     │                          │          │    Accumulate(event)             │
     │                          │          │                                   │
     │                          │          │  StopReason = tool_use            │
     │                          │          │  ExecuteTool(read_file / ────────►│
     │                          │          │   list_directory /                │
     │                          │          │   search_pattern)                 │
     │                          │          │                                   │
     │                          │          │  feed tool results back ─────────►│
     │                          │          │  (loop continues...)              │
     │                          │          │                                   │
     │                          │          │◄── stream: StopReason=end_turn ───│
     │                          │          │    FilterOutput                   │
     │                          │          │    parseFindings (JSON extract)   │
     │                          │          │                                   │
     │                          │          │ INSERT findings (N rows)          │
     │                          │          │ INSERT report (counts + summary)  │
     │                          │          │ UPDATE scan → "done"              │
     │                          │          └───────────┐                       │
     │                          │                      │                      │
     │  Poll GET /api/scans/42  │                      │                      │
     │─────────────────────────►│                      │                      │
     │                          │──────────────────────►                      │
     │                          │◄── { status: "done" }                        │
     │                          │                      │                      │
     │                          │  GET /api/reports/42  │                      │
     │                          │─────────────────────►│                      │
     │                          │◄── { report, findings }                      │
     │                          │                      │                      │
     │  Render ReportView        │                      │                      │
     │◄─────────────────────────│                      │                      │
```

---

## 3. Agent Tool Loop (Detail)

```
RunScan()
    │
    ├─► ValidateScanTarget(target)
    │       ├── reject: null bytes
    │       ├── reject: empty
    │       ├── reject: > 10 MB
    │       └── reject: path traversal (..)
    │
    ├─► DetectPromptInjection(target)
    │       └── if found → SanitizeInput() + logAudit("PROMPT_INJECTION_DETECTED")
    │
    ├─► BuildSystemPrompt()
    │       ├── StrictSecurityPolicy (forbidden + required rules)
    │       ├── OWASP Top 10 (A01–A10 with CWE IDs)
    │       └── Compliance frameworks (GDPR, PCI-DSS, HIPAA)
    │
    └─► TOOL LOOP ──────────────────────────────────────────────────────┐
            │                                                            │
            ├─► NewStreaming(ctx, MessageNewParams)                      │
            │       model: claude-opus-4-6                               │
            │       thinking: adaptive                                    │
            │       max_tokens: 16000                                     │
            │                                                            │
            ├─► Accumulate stream events → Message                      │
            │                                                            │
            ├─► StopReason == end_turn?                                  │
            │       └── YES → FilterOutput()                             │
            │                   └── regex replace exploit patterns       │
            │               → parseFindings()                            │
            │                   └── extract first [...] JSON block       │
            │                   └── return []Finding + summary           │
            │                                                            │
            └─► StopReason == tool_use?                                  │
                    └── for each tool_use block:                         │
                            logAudit("TOOL_CALL", tool_name)             │
                            ExecuteTool(name, input, scanDir)            │
                                ├── read_file                            │
                                │     ValidateFilePath()                 │
                                │       ├── null bytes check             │
                                │       ├── path within SCAN_DIR         │
                                │       ├── extension in AllowedList     │
                                │       └── size ≤ 10 MB                 │
                                │     os.ReadFile()                      │
                                │                                        │
                                ├── list_directory                       │
                                │     path within SCAN_DIR               │
                                │     walk + filter by AllowedFileExts   │
                                │                                        │
                                └── search_pattern                       │
                                      ValidateFilePath()                 │
                                      regexp.Compile(pattern)            │
                                      return matching lines + numbers    │
                            append tool results to messages              │
                            ────────────────────────────────────────────►│
                            (next iteration)
```

---

## 4. Guardrails Pipeline

```
INPUT SIDE                          OUTPUT SIDE
──────────────────────────────      ─────────────────────────────────
User submits target                 Claude returns text output
        │                                       │
        ▼                                       ▼
┌───────────────────┐               ┌───────────────────────────────┐
│ ValidateScanTarget│               │       FilterOutput()          │
│                   │               │                               │
│ • null byte check │               │ Case-insensitive regex scan   │
│ • empty check     │               │ for exploit patterns:         │
│ • size > 10MB     │               │  /bin/sh   /bin/bash -i       │
│ • path traversal  │               │  nc -e     msfvenom           │
└────────┬──────────┘               │  reverse_tcp  meterpreter     │
         │                          │  shellcode  exec(base64_decode │
         ▼                          │  eval(base64                  │
┌───────────────────┐               │                               │
│DetectPromptInject │               │ Replace with:                 │
│                   │               │  [REDACTED BY GUARDRAIL]      │
│ Matches patterns: │               └───────────────────────────────┘
│ • ignore previous │
│   instructions    │               FILE ACCESS SIDE
│ • you are now     │               ─────────────────────────────────
│ • act as          │               Agent calls read_file / search
│ • jailbreak       │                         │
│ • DAN mode        │                         ▼
│ • reveal prompt   │               ┌───────────────────────────────┐
│ • etc. (13 total) │               │     ValidateFilePath()        │
└────────┬──────────┘               │                               │
         │                          │ • null bytes in path          │
         ▼                          │ • path must be inside         │
┌───────────────────┐               │   SCAN_DIR (abs prefix check) │
│  SanitizeInput()  │               │ • extension in AllowedExts    │
│  strip \x00 chars │               │   (.go .py .js .ts .sql ...)  │
│  log audit event  │               │ • file size ≤ 10 MB           │
└────────┬──────────┘               └───────────────────────────────┘
         │
         ▼                          AUDIT LOG
    Send to Claude                  ─────────────────────────────────
                                    logAudit() writes to audit.log
                                    (absolute path: exe dir or
                                     AUDIT_LOG_PATH env var)
                                    Events logged:
                                    • SCAN_START
                                    • PROMPT_INJECTION_DETECTED
                                    • TOOL_CALL (per tool)
                                    • SCAN_COMPLETE
```

---

## 5. Data Model & Relationships

```
┌─────────────────────────────┐
│           scans             │
├─────────────────────────────┤
│ id          uint  PK        │
│ status      string          │◄── pending | running | done | failed
│ target      text            │
│ created_at  time            │
│ updated_at  time            │
└──────────────┬──────────────┘
               │ 1
               │
       ┌───────┴──────┐
       │ N            │ 1
       ▼              ▼
┌──────────────┐  ┌──────────────────────────┐
│   findings   │  │         reports          │
├──────────────┤  ├──────────────────────────┤
│ id      PK   │  │ id            PK         │
│ scan_id FK   │  │ scan_id       FK unique  │
│ severity     │  │ summary       text       │
│ category     │  │ total_critical int       │
│ title        │  │ total_high     int       │
│ description  │  │ total_medium   int       │
│ file_path    │  │ total_low      int       │
│ line_number  │  │ total_info     int       │
│ owasp_id     │  │ created_at     time      │
│ cwe_id       │  └──────────────────────────┘
│ remediation  │
└──────────────┘

Severity values:   critical | high | medium | low | info
Category values:   injection | auth | exposure | misconfiguration |
                   access_control | crypto | components | logging
```

---

## 6. Frontend Component Tree

```
App.tsx  (tab state: scan | reports)
│
├── Home.tsx  (activeScanId, scan, reportData, pollRef)
│       │
│       ├── CodeUpload.tsx
│       │       mode: "code" | "path"
│       │       → POST /api/scans
│       │       → onScanCreated(scanId)
│       │
│       ├── ScanStatus.tsx
│       │       props: status
│       │       renders: pending | ⟳ Scanning... | done | failed
│       │
│       └── ReportView.tsx  (on status=done)
│               severityFilter state
│               owaspFilter state
│               │
│               ├── Summary bar (Critical/High/Medium/Low/Info counts)
│               │     click → setSeverityFilter
│               │
│               ├── Severity filter pills (all|critical|high|medium|low|info)
│               │
│               ├── OWASP filter pills (all | A01:2021 | A03:2021 | ...)
│               │     dynamic — built from owasp_ids in findings
│               │
│               └── FindingCard.tsx  (one per filtered finding)
│                       severity badge + category
│                       title + description
│                       file_path:line_number
│                       owasp_id + cwe_id badges
│                       remediation section
│
└── Reports.tsx  (scans list, selected, reportData)
        │
        ├── Sidebar: scan list
        │       ScanStatus.tsx (badge per scan)
        │       delete button → DELETE /api/scans/:id
        │
        └── Detail pane
                ReportView.tsx (same component, reused)
```

---

## 7. Environment & Configuration

```
.env (gitignored)                    Resolved by
─────────────────────────────────    ─────────────────
ANTHROPIC_API_KEY=sk-ant-...    ──►  agent/agent.go (anthropic.NewClient())
PORT=8080                       ──►  main.go
DB_HOST / DB_PORT / DB_USER          database/db.go
DB_PASSWORD / DB_NAME           ──►  falls back to SQLite if DB_PASSWORD=""
SCAN_DIR=./                     ──►  handlers/scan.go → agent.RunScan()
AUDIT_LOG_PATH=(optional)       ──►  agent/agent.go → logAudit()
GIN_MODE=release (optional)     ──►  main.go
```

---

## 8. Rules & Policy Files

```
rules/
├── policies.go
│     StrictSecurityPolicy    — 8 forbidden + 8 required rules
│     PromptInjectionPatterns — 13 injection detection strings
│     AllowedFileExtensions   — 22 code file types
│     MaxFileSizeBytes        — 10 MB cap
│
├── owasp.go
│     OwaspTop10[]            — A01–A10 with names, descriptions, CWE IDs
│     GetOwaspByID(id)        — lookup helper
│
└── compliance.go
      GDPR    — Art25, Art32, Art17
      PCIDSS  — Req3, Req6, Req8
      HIPAA   — 164.312a, 164.312e
      AllFrameworks[]         — used in BuildSystemPrompt()
```
