# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Architecture

This is a Go-based news chat application using a 3-layered architecture:

- **Handler layer** (`handler/`): HTTP request handling and routing
- **Service layer** (`service/`): Business logic 
- **Store layer** (`store/`): Data persistence (currently empty in v0)
- **Connection layer** (`connection/`): External API calls (currently empty in v0)

The layers follow dependency injection patterns where handlers depend on services, and services depend on stores. Each layer is in its own package directory.

## Common Commands

```bash
# Run the server
go run main.go

# Test the health endpoint after starting server
curl http://localhost:8080/health

# Stop background server (if started with &)
kill %1

# Kill process on port 8080 if needed
lsof -ti:8080 | xargs kill -9
```

## Development Notes

- Server runs on port 8080 by default
- Please feel free to disagree with me. If you disagree with something I say, tell me. Your critical feedback is essential.
## IMPORTANT: Server Testing Protocol

**ALWAYS follow this sequence when testing server changes:**
1. Start server: `go run main.go &`
2. Test endpoint: `curl http://localhost:8080/health`
3. Verify response: Should return `{"status":"healthy"}`
4. Stop server: `lsof -ti:8080 | xargs kill -9`
5. Verify stopped: `lsof -ti:8080` (should show error/no output)

**The `kill %1` method is unreliable. Always use `lsof -ti:8080 | xargs kill -9` for consistent cleanup.**

**Never leave servers running unattended after testing.**