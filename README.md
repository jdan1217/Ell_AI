# Ell_AI

**An AI-powered web application security testing proxy built from scratch in Go.**

Ell_AI is an open-source project inspired by tools like Burp Suite. Its goal is to combine HTTP/HTTPS traffic inspection and manipulation with AI-assisted vulnerability analysis and automated security-testing workflows.

The project is being developed incrementally, starting with a reliable proxy and traffic-management foundation before adding interactive testing tools and AI capabilities.

## Current Status

Ell_AI currently supports:

- HTTP proxying and request/response capture.
- HTTPS interception using a locally generated certificate authority.
- Multiple HTTP requests over a single intercepted TLS connection.
- In-memory traffic history with lookup, filtering, pagination, and deletion.
- A separate HTTP management API.
- Concurrent client connections.

HTTPS interception has been manually verified with `curl`. The test suite passes with Go's race detector.

**Not implemented yet:** interactive request modification, Repeater, Intruder, a frontend, persistent storage, and AI-driven analysis.

## Features

| Component | Current capabilities |
|---|---|
| Proxy | Concurrent TCP connections and HTTP forwarding |
| HTTPS | TLS termination, dynamically generated host certificates, and verified upstream TLS |
| Traffic capture | Request/response methods, URLs, headers, bodies, protocols, timestamps, and durations |
| Traffic history | Thread-safe in-memory storage, lookup, pagination, filtering, and deletion |
| Management API | JSON endpoints for retrieving and managing captured traffic |
| Certificates | Persistent local ECDSA root CA and dynamically generated host certificates |

## Architecture

Ell_AI uses a modular-monolith structure, separating proxying, certificate management, traffic storage, configuration, and API functionality.

```text
Ell_AI/
├── main.go
├── internal/
│   ├── api/       # Management API
│   ├── cert/      # Root CA and host certificates
│   ├── config/    # Application configuration
│   ├── proxy/     # HTTP proxy and HTTPS interception
│   └── traffic/   # Traffic models and in-memory history
├── certs/         # Local certificates; excluded from Git
├── go.mod
└── README.md
```

## Technology

- **Backend:** Go 1.26+
- **Networking:** Go standard library (`net`, `net/http`, `bufio`)
- **TLS and certificates:** `crypto/tls`, `crypto/x509`, `crypto/ecdsa`
- **Frontend (planned):** React and TypeScript
- **Storage (planned):** PostgreSQL
- **AI (planned):** LLMs, open-weight models, and agent workflows
- **Deployment (planned):** Docker and Docker Compose

## Getting Started

### Requirements

- Go 1.26 or later
- Git

### Installation

```bash
git clone https://github.com/jdan1217/Ell_AI.git
cd Ell_AI
go mod download
```

### Run

```bash
go run .
```

By default, Ell_AI starts:

| Service | Address | Purpose |
|---|---|---|
| Proxy | `127.0.0.1:8080` | Accepts and forwards HTTP and HTTPS proxy traffic |
| Management API | `127.0.0.1:8081` | Provides access to captured traffic |

On first startup, Ell_AI creates a local root CA in `certs/`:

- `certs/ca.crt` — Root CA certificate
- `certs/ca.key` — Root CA private key

The CA is reused on subsequent starts. To inspect HTTPS traffic, import `certs/ca.crt` into the trust store used by your browser or HTTP client. Firefox may use its own certificate store.

Only trust this CA on systems you control and use for authorized testing. **Never commit or share `certs/ca.key`.**

### Try the Proxy

HTTP:

```powershell
curl.exe --proxy http://127.0.0.1:8080 http://example.com/
```

HTTPS:

```powershell
curl.exe -v --proxy http://127.0.0.1:8080 --cacert .\certs\ca.crt https://example.com/
```

The client must trust the Ell_AI root CA for certificate verification to succeed.

## Management API

The management API is available at `http://127.0.0.1:8081`.

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/traffic` | List captured traffic |
| `GET` | `/api/traffic/{id}` | Retrieve one traffic entry |
| `DELETE` | `/api/traffic/{id}` | Delete one traffic entry |
| `DELETE` | `/api/traffic` | Clear traffic history |

The traffic list supports these optional query parameters:

| Parameter | Description | Default |
|---|---|---|
| `limit` | Maximum entries returned (1–500) | `50` |
| `offset` | Number of entries to skip | `0` |
| `method` | Filter by HTTP method | — |
| `url` | Filter by URL substring | — |

Examples:

```powershell
# List traffic
curl.exe http://127.0.0.1:8081/api/traffic

# Retrieve one entry
curl.exe http://127.0.0.1:8081/api/traffic/ENTRY_ID

# Filter and paginate
curl.exe "http://127.0.0.1:8081/api/traffic?method=GET&url=example.com&limit=20&offset=0"

# Delete one entry
curl.exe -X DELETE http://127.0.0.1:8081/api/traffic/ENTRY_ID

# Clear all traffic
curl.exe -X DELETE http://127.0.0.1:8081/api/traffic
```

Traffic entries include request and response data, a unique ID, timestamp, and processing duration. Request and response bodies appear as Base64-encoded values in JSON because they are stored as Go `[]byte` fields.

**Storage note:** traffic history is currently held in memory and is cleared when Ell_AI stops.

## Development

Run the full test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

## Roadmap

Development is focused on building a dependable security-testing workflow in stages:

- [x] HTTP proxy and forwarding
- [x] Concurrent and persistent client connections
- [x] Request and response capture
- [x] In-memory traffic history
- [x] Management API
- [x] Local certificate authority and host certificates
- [x] HTTPS TLS interception and forwarding
- [x] Capture intercepted HTTPS traffic
- [ ] Pause, inspect, modify, forward, and drop requests
- [ ] Build Repeater and Target functionality
- [ ] Build Intruder-style automated testing
- [ ] Expand traffic filtering and inspection
- [ ] Build a web-based frontend
- [ ] Add persistent storage with PostgreSQL
- [ ] Integrate AI models and agent-based analysis
- [ ] Develop automated vulnerability-testing workflows
- [ ] Add Docker-based deployment

## Security and Responsible Use

Ell_AI is intended for authorized security assessments, application testing, and educational research. Only configure it to inspect systems you own or have permission to test.

Protect the local CA private key. Future active-testing features are intended to include scope restrictions and configurable egress controls to help keep testing within authorized boundaries.
