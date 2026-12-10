**# Ell_AI – AI-Powered Penetration Testing Proxy**



Ell_AI is an open-source, AI-powered web application security testing proxy being developed from scratch in Go.



Inspired by tools like Burp Suite, Ell_AI aims to combine HTTP/HTTPS traffic inspection and manipulation with AI-driven vulnerability discovery, request analysis, and automated penetration-testing workflows.



The long-term goal is to build a modular security-testing platform that combines traditional application-security capabilities with modern AI models and agent-based workflows.



**\*\*Project status:\*\*** Active development — functional HTTP and HTTPS proxying, TLS interception, request/response traffic capture, persistent client connections, traffic history, management API, and local certificate management.



\---



**## Project Goals**



\- **\*\*Traffic interception:\*\*** Capture, inspect, modify, and forward HTTP/HTTPS requests and responses.

\- **\*\*Request analysis:\*\*** Analyze HTTP methods, URLs, headers, parameters, cookies, and request bodies.

\- **\*\*HTTPS interception:\*\*** Decrypt encrypted HTTPS traffic using a locally trusted certificate authority.

\- **\*\*Traffic management:\*\*** Maintain request history and support retrieving, filtering, deleting, and replaying traffic.

\- **\*\*AI integration:\*\*** Incorporate LLMs and AI agents for vulnerability identification, request analysis, and security testing.

\- **\*\*Automated security testing:\*\*** Develop workflows for identifying common web-application vulnerabilities.

\- **\*\*Extensibility:\*\*** Maintain a modular architecture that supports additional testing capabilities and integrations.



**## Current Features**



\| Component | Functionality | Status |

\|---|---|---|

\| Proxy engine | TCP listener and concurrent client connections | Implemented |

\| HTTP forwarding | Parse, forward, and return HTTP requests/responses | Implemented |

\| Persistent connections | Multiple HTTP requests over a client connection | Implemented |

\| Traffic capture | Capture structured HTTP request/response data | Implemented |

\| Traffic history | Thread-safe in-memory transaction history | Implemented |

\| Management API | Retrieve traffic through HTTP endpoints | Implemented |

\| Traffic lookup | Retrieve individual transactions by unique ID | Implemented |

\| Pagination | Limit and offset support | Implemented |

\| Traffic filtering | Filter by HTTP method and URL substring | Implemented |

\| Traffic deletion | Delete one entry or clear all history | Implemented |

\| HTTPS CONNECT | Recognize CONNECT requests and establish TLS interception flow | Implemented and manually verified |

\| Local certificate authority | Generate and persist an ECDSA root CA | Implemented |

\| Host certificates | Dynamically generate hostname/IP certificates signed by the local CA | Implemented |

\| Client-side TLS | Terminate browser TLS connections using generated certificates | Implemented and manually verified |

\| Upstream TLS | Establish a separate TLS connection to the destination | Implemented and manually verified |

\| HTTPS request parsing | Decrypt and parse browser HTTP requests | Implemented and manually verified |

\| HTTPS forwarding | Forward decrypted requests and return upstream responses | Implemented and manually verified |

\| HTTPS traffic capture | Integrate intercepted requests/responses into traffic history | Implemented and manually verified |

\| Request interception | Pause, modify, forward, or drop requests | Planned |

\| Repeater / Intruder | Request replay and automated parameter testing | Planned |

\| AI analysis | AI-assisted vulnerability discovery and analysis | Planned |

\| Frontend | Web-based traffic inspection dashboard | Planned |



**\*\*HTTPS distinction:\*\*** Ell_AI now performs TLS interception rather than simply relaying encrypted traffic. It terminates the client-side TLS connection using a dynamically generated certificate, establishes a separately verified upstream TLS connection, forwards decrypted HTTP requests, returns upstream responses to the client, and records intercepted HTTPS transactions in the shared traffic history. Multiple HTTP requests can be processed over the same intercepted TLS connection.



**## Architecture**



Ell_AI follows a modular-monolith architecture, separating proxy functionality, certificate management, traffic management, configuration, and API functionality into individual packages.



\`\`\`text

Ell_AI/

├── main.go

├── dial/

│   └── main.go

├── certs/                 # Locally generated; excluded from Git

│   ├── ca.crt

│   └── ca.key

├── internal/

│   ├── api/

│   │   ├── server.go

│   │   └── server_test.go

│   ├── cert/

│   │   ├── authority.go

│   │   ├── authority_test.go

│   │   └── certificate.go

│   ├── config/

│   │   ├── config.go

│   │   └── config_test.go

│   ├── proxy/

│   │   ├── server.go

│   │   ├── request.go

│   │   ├── tunnel.go

│   │   ├── transport.go

│   │   └── \*\_test.go

│   └── traffic/

│       ├── entry.go

│       ├── history.go

│       ├── request.go

│       ├── response.go

│       └── \*\_test.go

├── .gitignore

├── go.mod

└── README.md

\`\`\`



*\*The tree illustrates the current package organization; test files and additional implementation files may vary as development continues.\**



**### Component Responsibilities**



**\*\*Proxy (\`internal/proxy\`)\*\***

\- Accepts incoming TCP connections.

\- Parses HTTP/1.x requests.

\- Forwards HTTP requests using Go's \`http.Transport\`.

\- Handles concurrent client connections and persistent HTTP connections.

\- Recognizes HTTPS CONNECT requests.

\- Establishes a TLS connection with the browser using a dynamically generated host certificate.

\- Establishes a separate upstream TLS connection to the destination.

\- Parses decrypted HTTP requests received from the browser.

\- Preserves bytes buffered while parsing the CONNECT request when transitioning to TLS.



**\*\*Certificate Management (\`internal/cert\`)\*\***

\- Generates an ECDSA P-256 root certificate authority.

\- Persists the CA certificate and private key locally.

\- Loads an existing CA or creates one during application startup.

\- Generates hostname and IP certificates signed by the local CA.

\- Supports certificate verification through standard Go X.509 functionality.



**\*\*Traffic (\`internal/traffic\`)\*\***

\- Defines structured request, response, and traffic-entry models.

\- Generates cryptographically random transaction IDs.

\- Records timestamps and request-processing durations.

\- Captures request and response headers and bodies.

\- Maintains thread-safe in-memory traffic history.

\- Supports lookup, pagination, filtering by method and URL, deletion by ID, and clearing history.



**\*\*API (\`internal/api\`)\*\***

\- Exposes HTTP endpoints for accessing captured traffic.

\- Provides individual traffic-entry retrieval and deletion.

\- Supports pagination and filtering through query parameters.

\- Supports clearing all traffic history.

\- Uses JSON serialization for communication with future frontend components.



**\*\*Configuration (\`internal/config\`)\*\***

\- Centralizes proxy configuration and default settings.



**## Technology Stack**



**### Backend**

\- Go 1.26.4

\- Go standard library, including:

  - \`net\`

  - \`net/http\`

  - \`bufio\`

  - \`io\`

  - \`crypto/tls\`

  - \`crypto/x509\`

  - \`crypto/ecdsa\`

  - \`crypto/elliptic\`

  - \`encoding/pem\`

  - \`sync\`

  - \`encoding/json\`



**### Frontend (planned)**

\- React

\- TypeScript



**### Data Storage**

\- In-memory traffic history (implemented)

\- PostgreSQL (planned)



**### AI Integration (planned)**

\- Large language models

\- Open-weight models

\- Agent-based workflows

\- API integrations



**### Deployment (planned)**

\- Docker

\- Docker Compose



\---



**## Getting Started**



**### Prerequisites**

\- Go 1.26.4 or later

\- Git

\- PowerShell, Command Prompt, or another terminal



**### Installation**



Clone the repository:



\`\`\`bash

git clone https\://github.com/jdan1217/Ell_AI.git

cd Ell_AI

\`\`\`



Download dependencies:



\`\`\`bash

go mod download

\`\`\`



**### Running Ell_AI**



Start the application:



\`\`\`bash

go run .

\`\`\`



By default, Ell_AI starts two local services:



\| Service | Address | Purpose |

\|---|---|---|

\| Proxy | \`127.0.0.1:8080\` | Accepts and forwards HTTP traffic and HTTPS CONNECT requests |

\| Management API | \`127.0.0.1:8081\` | Provides access to captured HTTP traffic |



On first startup, Ell_AI generates a local root CA and stores it under \`certs/\`:



\- \`certs/ca.crt\` — Root CA certificate.

\- \`certs/ca.key\` — Root CA private key.



The CA is reused across subsequent application startups.



**\*\*Important:\*\*** The \`certs/\` directory is excluded from Git. Never commit or publish the CA private key. Back it up securely if you need to preserve the trust relationship across installations.



Default proxy configuration:



\| Setting | Default |

\|---|---|

\| Host | \`127.0.0.1\` |

\| Port | \`8080\` |

\| Log level | \`INFO\` |

\| Interception enabled | \`false\` |



**### Configuring a Client**



Configure an HTTP client to use Ell_AI as its proxy.



Example using curl on Windows for HTTP:



\`\`\`powershell

curl.exe --proxy http\://127.0.0.1:8080 http\://example.com/

\`\`\`



For HTTPS, curl uses the HTTP \`CONNECT\` method:



\`\`\`powershell

curl.exe -v --proxy http\://127.0.0.1:8080 https\://example.com/

\`\`\`



**### HTTPS Certificate Trust**



To test TLS interception, the Ell_AI root CA must be trusted by the browser or client.



The generated root certificate is located at:



\`\`\`text

certs/ca.crt

\`\`\`



Import this certificate into the appropriate trusted root certificate store for the client being used. Firefox may use its own certificate store, depending on its configuration.



Only trust the Ell_AI CA on systems you control and use for authorized testing.



**\*\*Current status:\*\*** HTTPS interception now forwards the complete HTTP request/response exchange and records the resulting transactions in the same in-memory traffic history used by the HTTP proxy. The intercepted HTTPS path has been manually verified with curl, including multiple requests over a single TLS connection.



Traffic history is shared by the proxy and management API, remains in memory, and is cleared when the application stops.



\---



**## Management API**



Ell_AI includes a separate HTTP management API for accessing captured traffic.



Base address:



\`\`\`text

http\://127.0.0.1:8081

\`\`\`



**### Available Endpoints**



\| Method | Endpoint | Description |

\|---|---|---|

\| \`GET\` | \`/api/traffic\` | Retrieve captured traffic |

\| \`GET\` | \`/api/traffic/{id}\` | Retrieve an individual traffic entry |

\| \`DELETE\` | \`/api/traffic/{id}\` | Delete an individual traffic entry |

\| \`DELETE\` | \`/api/traffic\` | Clear all traffic history |



**### Retrieve Traffic History**



\`\`\`powershell

curl.exe http\://127.0.0.1:8081/api/traffic

\`\`\`



Returns captured traffic entries in JSON format.



**### Retrieve an Individual Traffic Entry**



\`\`\`powershell

curl.exe http\://127.0.0.1:8081/api/traffic/{id}

\`\`\`



Replace \`{id}\` with the unique ID of a captured transaction.



**### Pagination**



Traffic history supports pagination through \`limit\` and \`offset\` query parameters.



\`\`\`powershell

curl.exe "http\://127.0.0.1:8081/api/traffic?limit=20&offset=0"

\`\`\`



\| Parameter | Description | Default |

\|---|---|---|

\| \`limit\` | Maximum number of entries returned | \`50\` |

\| \`offset\` | Number of entries to skip | \`0\` |



Pagination constraints:

\- Minimum limit: \`1\`

\- Maximum limit: \`500\`

\- Offset must be nonnegative.

\- Invalid pagination parameters return HTTP \`400 Bad Request\`.



**### Filtering**



Traffic history can be filtered by HTTP method and URL substring.



\`\`\`powershell

curl.exe "http\://127.0.0.1:8081/api/traffic?method=GET&url=example.com"

\`\`\`



\| Parameter | Description |

\|---|---|

\| \`method\` | Match an HTTP method, case-insensitively |

\| \`url\` | Match a URL substring, case-insensitively |



Both filters are optional and can be combined with pagination.



**### Delete Traffic**



Delete one traffic entry:



\`\`\`powershell

curl.exe -X DELETE http\://127.0.0.1:8081/api/traffic/{id}

\`\`\`



Clear all traffic history:



\`\`\`powershell

curl.exe -X DELETE http\://127.0.0.1:8081/api/traffic

\`\`\`



Successful deletion operations return HTTP \`204 No Content\`. Deleting an ID that does not exist returns HTTP \`404 Not Found\`.



**### Traffic Entry Structure**



Each captured transaction contains:



**\*\*Request data\*\***

\- HTTP method

\- URL

\- Headers

\- Body

\- Protocol



**\*\*Response data\*\***

\- Status code

\- Headers

\- Body

\- Protocol



**\*\*Transaction metadata\*\***

\- Unique transaction ID

\- Timestamp

\- Processing duration



Request and response bodies are represented as Base64-encoded values in JSON because the underlying Go fields use \`[]byte\`.



Traffic history currently resides in memory and is lost when the application stops. Both the HTTP and intercepted HTTPS forwarding paths add individual request/response transactions to the shared history.



\---



**## Running Tests**



Run all project tests:



\`\`\`bash

go test ./...

\`\`\`



Run tests with verbose output:



\`\`\`bash

go test ./... -v

\`\`\`



Run tests with the Go race detector:



\`\`\`bash

go test -race ./...

\`\`\`



Run individual package tests:



\`\`\`bash

go test ./internal/proxy/... -v

go test ./internal/traffic/... -v

go test ./internal/api/... -v

go test ./internal/config/... -v

go test ./internal/cert/... -v

\`\`\`



Testing currently covers:

\- Configuration defaults.

\- HTTP request parsing.

\- HTTP forwarding and connection handling.

\- Traffic-entry construction.

\- Request and response data conversion.

\- Thread-safe traffic-history operations.

\- Traffic pagination and filtering.

\- Management API endpoints, deletion, and history clearing.

\- Certificate authority generation and persistence.

\- Dynamic hostname and IP certificate generation.

\- Certificate chain verification.



Manual testing has verified HTTP forwarding and the HTTPS interception lifecycle, including client-side TLS, upstream TLS, decrypted request parsing, upstream request forwarding, response delivery to the client, traffic-history capture, and multiple requests over one intercepted TLS connection.



\---



**## Development Roadmap**



Development is being approached incrementally, prioritizing a reliable proxy engine and traffic-management foundation before introducing advanced security-testing and AI functionality.



**### 1. Project Foundation**

\- [x] Initialize Go project and repository.

\- [x] Implement initial configuration.

\- [x] Create TCP listener.

\- [x] Accept concurrent client connections using goroutines.

\- [x] Implement shared HTTP transport.

\- [x] Separate request-parsing functionality.

\- [x] Implement request-parsing unit tests.

\- [x] Configure and run Go race-detector tests.



**### 2. HTTP Proxy Engine**

\- [x] Parse incoming HTTP requests.

\- [x] Forward requests using \`http.Transport.RoundTrip()\`.

\- [x] Receive upstream HTTP responses.

\- [x] Return upstream responses to clients.

\- [x] Verify end-to-end HTTP forwarding using curl.

\- [x] Support persistent HTTP connections.

\- [x] Implement basic request inspection and logging.

\- [ ] Implement request modification before forwarding.

\- [ ] Improve transport configuration, timeouts, and connection management.



**### 3. Traffic Data Model and History**

\- [x] Create structured traffic-entry models.

\- [x] Generate cryptographically random traffic IDs.

\- [x] Capture timestamps and processing durations.

\- [x] Capture request methods, URLs, headers, bodies, and protocols.

\- [x] Deep-copy HTTP header values.

\- [x] Restore request and response bodies after reading.

\- [x] Implement traffic-entry unit tests.

\- [x] Integrate traffic capture into the HTTP proxy lifecycle.

\- [x] Implement thread-safe in-memory traffic history.

\- [x] Implement traffic retrieval by ID.

\- [x] Implement paginated traffic retrieval.

\- [x] Implement filtering by HTTP method and URL.

\- [x] Implement deletion by ID and clearing all history.

\- [x] Test history operations and concurrent access.

\- [ ] Integrate decrypted HTTPS traffic into traffic history.



**### 4. Management API**

\- [x] Implement separate management API server.

\- [x] Implement \`GET /api/traffic\`.

\- [x] Implement \`GET /api/traffic/{id}\`.

\- [x] Implement \`DELETE /api/traffic/{id}\`.

\- [x] Implement \`DELETE /api/traffic\`.

\- [x] Implement JSON serialization.

\- [x] Implement pagination using limit and offset.

\- [x] Validate pagination parameters.

\- [x] Implement method and URL filtering.

\- [x] Add API endpoint and pagination tests.

\- [ ] Expand filtering to status code, host, and other attributes.



**### 5. HTTPS Support and TLS Interception**

\- [x] Recognize HTTP \`CONNECT\` requests.

\- [x] Establish an upstream TCP connection for CONNECT requests.

\- [x] Return \`200 Connection Established\` to the client.

\- [x] Implement bidirectional encrypted byte relay in the initial tunnel implementation.

\- [x] Preserve buffered client data when transitioning from HTTP parsing to tunneling.

\- [x] Generate a local ECDSA root certificate authority.

\- [x] Persist and reload the CA certificate and private key.

\- [x] Generate dynamic hostname and IP certificates.

\- [x] Sign generated host certificates using the local CA.

\- [x] Establish client-side TLS connections.

\- [x] Establish separate upstream TLS connections.

\- [x] Parse decrypted HTTP requests from the browser.

\- [x] Forward decrypted HTTP requests to the upstream server.

\- [x] Read upstream HTTP responses.

\- [x] Return upstream responses to the browser.

\- [x] Support multiple HTTP requests over an intercepted TLS connection.

\- [x] Integrate HTTPS request/response capture into traffic history.

\- [x] Verify HTTPS browsing end-to-end with curl.



**### 6. Traffic Interception and Security Testing**

\- [ ] Build request/response interception engine.

\- [ ] Implement pause, forward, modify, and drop functionality.

\- [ ] Develop Repeater functionality.

\- [ ] Develop Target functionality.

\- [ ] Develop Intruder functionality.

\- [ ] Implement scope restrictions and egress policies.



**### 7. Frontend and AI Integration**

\- [ ] Build web-based frontend dashboard.

\- [ ] Integrate frontend with management API.

\- [ ] Implement traffic-inspection interface.

\- [ ] Integrate AI models and agent workflows.

\- [ ] Implement AI-assisted request and response analysis.

\- [ ] Develop automated vulnerability-testing workflows.



**### 8. Storage and Deployment**

\- [ ] Implement persistent traffic storage.

\- [ ] Integrate PostgreSQL.

\- [ ] Containerize with Docker.

\- [ ] Implement Docker Compose deployment.

\- [ ] Develop setup and usage documentation.



\---



**## Current Status and Limitations**



Ell_AI currently has a functional HTTP and HTTPS forwarding proxy, automatic request/response traffic capture, a separate management API, and local certificate management. HTTPS interception terminates client-side TLS, establishes a separate upstream TLS connection, forwards decrypted requests, returns upstream responses, and records transactions in the shared traffic history.



The HTTPS path supports multiple HTTP requests over a single intercepted TLS connection. This behavior has been manually verified with curl. The project test suite also passes with Go's race detector.



Current limitations:

\- Requests cannot yet be paused, modified, or dropped through an interception workflow.

\- Traffic history is stored in memory and is not persistent.

\- Filtering is currently limited to HTTP method and URL.

\- There is no frontend dashboard.

\- AI-driven analysis and automated security testing remain planned features.



**### Next Development Milestone**



Build the request/response interception layer on top of the now-functional HTTP and HTTPS proxy paths:



1\. Add the ability to pause, inspect, modify, forward, and drop requests.

2\. Extend traffic filtering and inspection capabilities.

3\. Begin implementing Repeater and Target functionality.



\---



**## Learning Objectives**



Ell_AI is being built from scratch to develop practical engineering knowledge across several areas:



\- Go programming, concurrency, goroutines, and error handling.

\- TCP/IP networking and HTTP protocol internals.

\- TLS, certificate management, and HTTPS interception.

\- Secure software architecture and modular application development.

\- Database design and API development.

\- AI integration, LLM orchestration, and agentic workflows.

\- Automated application-security testing.



The project is intended to serve as both a functional security-engineering tool and a practical demonstration of backend development, application security, networking, and AI engineering.



**## Security and Responsible Use**



Ell_AI is intended for authorized security assessments, application testing, and educational research.



The local CA private key must be protected and must never be committed to source control. Generated certificates and private keys are excluded from the Git repository.



Future testing functionality will incorporate scope restrictions, authorization controls, and configurable egress policies to help prevent testing outside approved environments.



Users are responsible for ensuring they have permission to test the systems they target.