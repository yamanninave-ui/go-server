Go Echo test server

This small server provides two endpoints for local testing with the React chat UI:

- GET /health — simple health check
- POST /chat — accepts JSON { message, history } and returns { reply }

Quick start (requires Go installed):

```powershell
cd go-server
go mod download
go run .
```

The server listens on port 3000 by default.

Example request with curl:

```powershell
curl -X POST http://localhost:3000/chat -H "Content-Type: application/json" -d '{ "message": "Hello", "history": [] }'
```

Example response:

```json
{ "reply": "Echo: Hello" }
```

You can change the port in `main.go` when calling `e.Start(":3000")`.
