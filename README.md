# Planned Obsolescence Service (POS)

The Planned Obsolescence Service (POS) is a fast, Go-based reverse proxy application designed to artificially introduce configurable latency into web requests. It's an ideal microservice for deprecating endpoints, allowing you to gently push users and automated clients off legacy versions (e.g., `/api/v1`) by intentionally slowing down their response times before they are fully decommissioned.

## How It Works

1. **Request Reception:** A downstream application sends a request to POS.
2. **Header Interpretation:** POS intercepts the request and extracts two headers:
   - `delay`: The time in milliseconds to hold the request. (Note: Hard-capped at 300 seconds to prevent resource exhaustion).
   - `return`: The upstream destination URL that the request should be forwarded to.
3. **Artificial Latency:** The server sleeps for the requested duration.
4. **Proxy Forwarding:** Using Go's standard `httputil.ReverseProxy`, POS seamlessly forwards the request body and original headers to the destination `return` URL. It also injects a custom `X-POS-Delay-Applied: true` header so the upstream service knows the penalty delay was already applied.

## Features

- **Performant Core:** Written entirely in Go via the standard `net/http` stack for extreme throughput.
- **Observability:** 
  - Exposes an out-of-the-box `/metrics` endpoint using `prometheus/client_golang` (tracking request counts, error spikes, and delay duration histograms).
  - Implements lightweight, zero-allocation structured JSON logging via Go's native `log/slog`.
- **Bulletproof Deployment:** Uses a two-stage `Dockerfile`. The app is compiled statically, then packaged directly `FROM scratch` to guarantee an absolutely zero-surface-area attack profile.
- **CI/CD Built In:** Ships with a `.github/workflows/ci.yml` pipeline that guards the repository by running tests and validating the container build process on all pull requests.

## Getting Started

### Local Development

1. Ensure `go 1.24+` is installed.
2. Run the application from the project root:
   ```bash
   go run main.go
   ```
3. Test the configurable behavior with cURL:
   ```bash
   curl -X GET http://localhost:8080/ \
     -H "delay: 1500" \
     -H "return: https://httpbin.org/get"
   ```

### Docker

Build and run the extremely lightweight artifact:
```bash
docker build -t pos:latest .
docker run -p 8080:8080 pos:latest
```

## How It Was Built (Origins & Prompts)

This microservice was generated using an AI coding assistant. Below are snippets of the original context and prompts used to spawn the behavior and determine its architectural patterns!

**Original Generation Prompt by the User:**
> "I'd like to create a new application called "Planned Obsolescence Service", or POS for short. The goal of this application is to add a configurable delay to web requests by allowing other applications to redirect to this service. For example, if an auth app receives a request on its deprecated `/api/v1` endpoint instead of its new `/api/v2` endpoint, and the request doesn't have a `delay` header attached from the POS, it will send the request to POS with a `delay` header indicating how long to hold onto the request in ms and a `return` header indicating the return location, then the POS will send it back to where it came from using the `return` header after it applies the delay. It should be written in Go, should have tests, a Dockerfile for building the artifact, should have github action workflows for building the docker image and testing the application code, and should be configured for logging and prometheus scraping."

**Architectural Discussions & Pivot:**
While discussing the "Implementation Plan", two major considerations organically shaped the final product instead of just executing blindly:

1. **Robust Proxying over HTTP 307 Redirects:** Initially, relying on an HTTP `307 Temporary Redirect` back to the client was proposed. However, since the client's browser (or automated caller) is technically in control of the next HTTP request, it may strip crucial secure headers—such as `Authorization` tokens or `Cookie` payloads—when moving across different domains. Thus, the decision was finalized to make POS act as a true **Reverse Proxy** via `httputil.ReverseProxy`. This guarantees payload hygiene and permits unconditional injection of the internal `X-POS-Delay-Applied: true` header to inform upstream that a delay already happened.
2. **Safe Delay Caps:** A safety limit of heavily restricted delays was added (`300000ms`, or 5 minutes). This mechanism prevents runaway microservices from tying up POS's HTTP connection pooling resources for hours on end attempting to sleep rogue connections.
