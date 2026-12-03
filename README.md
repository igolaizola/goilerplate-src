# My App

A production-ready Go SaaS backend with a JSON API and no native frontend.

## Documentation

Visit [goilerplate.com/docs](https://goilerplate.com/docs).

## Configuration

Copy `.env.example` to `.env`. The generated example is the complete Env contract for this project's selected features.

Brand identity lives in `internal/brand`. The framework, database, mailer, payment provider, and included modules live in generated Go source. Env contains only deployment coordinates, external IDs, operator switches, and secrets.

## JSON API

The API lives under `/api/v1`. Its OpenAPI 3.1 document is `internal/api/openapi.yaml`, served at `/api/v1/openapi.yaml`. Sign in with an `/api/v1/auth` endpoint and send the token as `Authorization: Bearer <token>`. Set `CORS_ALLOWED_ORIGINS` to the browser origins that may call the API.

Users create personal API tokens with `POST /api/v1/account/tokens`. A token is shown once, has the `read` scope or `read` and `write`, is bound to one workspace, and works only on the operations whose `openapi.yaml` entry lists `apiTokenAuth`.

`APP_URL` is the URL of your frontend. Emails link to `APP_URL/auth/...`, and your frontend calls the matching `/api/v1/auth/.../verify` endpoint with the token from the link.

OAuth sign-in starts at `API_URL/auth/{provider}`, returns to `API_URL/auth/{provider}/callback`, and ends at `APP_URL/app` with a session cookie for the `API_URL` host. `API_URL` defaults to `APP_URL`. When they differ, both must share a site, for example `app.example.com` and `api.example.com`.

## MCP server

Your users connect their AI agents to `/mcp` on this server, for example `https://example.com/mcp`. It speaks MCP over Streamable HTTP and accepts only personal API tokens as `Authorization: Bearer pat_...`. A `read` token can call the read tools; changes need a token with `read` and `write`.

Tools: `whoami`, `list_workspaces`, `get_workspace`, `list_activity` and `get_billing` (read), `invite_member` and `rename_workspace` (write). A token is bound to one workspace, and the workspace tools stay inside it. Checkout, billing management, deletions, role changes, member removal, admin, passwords and email are never tools.

Claude Code:

```bash
claude mcp add --transport http app https://example.com/mcp --header "Authorization: Bearer pat_..."
```

Claude Desktop and claude.ai: open Customize, Connectors, Add custom connector. Enter the `/mcp` URL, choose "No sign in" under Authentication, and add the request header `Authorization` with the value `Bearer pat_...`. Claude connects from Anthropic's cloud, so the URL must be reachable from the internet. Request headers on custom connectors are in beta and not available to every organization yet. For a server on your machine, or when your organization has no Request headers field, add the local `mcp-remote` bridge to `claude_desktop_config.json` instead:

```json
{
  "mcpServers": {
    "app": {
      "command": "npx",
      "args": ["mcp-remote", "http://localhost:8090/mcp", "--header", "Authorization:${AUTH_HEADER}"],
      "env": {"AUTH_HEADER": "Bearer pat_..."}
    }
  }
}
```

Cursor, in `.cursor/mcp.json` with the token in the `API_TOKEN` environment variable:

```json
{
  "mcpServers": {
    "app": {
      "url": "https://example.com/mcp",
      "headers": {"Authorization": "Bearer ${env:API_TOKEN}"}
    }
  }
}
```

VS Code, in `.vscode/mcp.json`. VS Code asks for the token once and stores it:

```json
{
  "inputs": [
    {"type": "promptString", "id": "api-token", "description": "Personal API token", "password": true}
  ],
  "servers": {
    "app": {
      "type": "http",
      "url": "https://example.com/mcp",
      "headers": {"Authorization": "Bearer ${input:api-token}"}
    }
  }
}
```

Add your own tool next to its service. The services a tool may call are listed in `mcp.Services` in `internal/mcp/server.go` and passed in `internal/routes/routes.go`. This example is tested in `internal/mcp/example_test.go`; inside `internal/mcp`, drop the `mcp.` prefixes and call it from `registerTools` in `internal/mcp/tools.go`:

```go
type nameInput struct {
	Name string `json:"name" jsonschema:"the new display name"`
}

func registerNameTool(server *mcpsdk.Server, services mcp.Services) {
	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "set_display_name",
		Description: "Changes the display name of the user this token acts for. Needs a token with read and write access.",
	}, mcp.Write(func(ctx context.Context, caller mcp.Caller, input nameInput) (api.UserResponse, error) {
		err := validation.ValidateName(input.Name)
		if err != nil {
			return api.UserResponse{}, mcp.InvalidField("name", api.FieldMessage(err))
		}
		user, err := services.Users.UpdateName(caller.User.ID, input.Name)
		if err != nil {
			return api.UserResponse{}, err
		}
		return api.UserResponse{User: api.NewUser(user)}, nil
	}))
}
```

`mcp.Write` checks the `write` scope before the body runs, and errors come back with the JSON API codes.

## License

This project is yours. goilerplate generated it under the 0BSD license, so no notice or attribution is required. Add the license you want for your own code.
