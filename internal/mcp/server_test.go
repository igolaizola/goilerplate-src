package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/igolaizola/goilerplate/internal/api"
	"github.com/igolaizola/goilerplate/internal/mcp"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolsMatchTheSelection(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "lister")
	token, _ := createToken(t, env, owner)
	session := connectMemory(t, env.server, owner, token)

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(result.Tools))
	for _, tool := range result.Tools {
		names = append(names, tool.Name)
		if tool.OutputSchema == nil || tool.InputSchema == nil {
			t.Errorf("%s has no input or output schema", tool.Name)
		}
		if !strings.Contains(tool.Description, "Needs the read scope.") && !strings.Contains(tool.Description, "Needs a token with read and write access.") {
			t.Errorf("%s description does not state its scope: %s", tool.Name, tool.Description)
		}
		write := strings.Contains(tool.Description, "read and write access")
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint == write {
			t.Errorf("%s read-only hint does not match its scope", tool.Name)
		}
	}
	slices.Sort(names)
	want := []string{"get_billing", "whoami"}
	if !slices.Equal(names, want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}
}

func TestWhoAmIReturnsTheTokenUser(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "ada")
	seedOwner(t, env, "other")
	_, raw := createToken(t, env, owner)
	session := connectHTTP(t, env, raw)

	result := call(t, session, "whoami", nil)
	whoami := output[mcp.WhoAmI](t, result)
	if whoami.User.ID != owner.user.ID || whoami.User.Email != "ada@example.com" || whoami.Token.Name != "Agent" || strings.Join(whoami.Token.Scopes, ",") != "read" {
		t.Fatalf("whoami = %#v", whoami)
	}
	if !strings.HasPrefix(text(result), "Signed in as Ada (ada@example.com)") || !strings.Contains(text(result), `"email":"ada@example.com"`) {
		t.Fatalf("text = %q", text(result))
	}
}

func TestMCPRequiresAPersonalAPIToken(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "guest")
	token, raw := createToken(t, env, owner)
	err := env.tokens.Revoke(owner.user.ID, token.ID)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	for name, authorization := range map[string]string{
		"no header":        "",
		"unknown token":    "Bearer pat_unknown",
		"revoked token":    "Bearer " + raw,
		"non-token bearer": "Bearer " + strings.Repeat("s", 43),
	} {
		request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json, text/event-stream")
		if authorization != "" {
			request.Header.Set("Authorization", authorization)
		}
		recorder := httptest.NewRecorder()
		env.handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized || !strings.HasPrefix(recorder.Header().Get("WWW-Authenticate"), "Bearer") {
			t.Fatalf("%s: status = %d, headers %v, body %s", name, recorder.Code, recorder.Header(), recorder.Body.String())
		}
		var envelope api.ErrorBody
		err := json.Unmarshal(recorder.Body.Bytes(), &envelope)
		if err != nil || envelope.Error.Code != "unauthenticated" {
			t.Fatalf("%s: body = %s", name, recorder.Body.String())
		}
	}
}

func TestMCPIsStateless(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "stateless")
	_, raw := createToken(t, env, owner)
	request := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	request.Header.Set("Authorization", "Bearer "+raw)
	recorder := httptest.NewRecorder()
	env.handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("GET status = %d, Allow %q", recorder.Code, recorder.Header().Get("Allow"))
	}

	session := connectHTTP(t, env, raw)
	if session.ID() != "" {
		t.Fatalf("session id = %q, want none", session.ID())
	}
	for range 2 {
		output[mcp.WhoAmI](t, call(t, session, "whoami", nil))
	}
}

func TestUnknownToolIsAProtocolError(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "unknown")
	_, raw := createToken(t, env, owner)
	session := connectHTTP(t, env, raw)
	_, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "delete_account"})
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("CallTool(delete_account) error = %v", err)
	}
}

func TestGetBillingReturnsThePlanWithoutLinks(t *testing.T) {
	env := newEnvironment(t)
	owner := seedOwner(t, env, "payer")
	_, raw := createToken(t, env, owner)
	session := connectHTTP(t, env, raw)

	result := call(t, session, "get_billing", nil)
	billing := output[mcp.Billing](t, result)
	if billing.Access == nil || billing.Access.PlanID != owner.subscription.PlanID || len(billing.Plans) == 0 {
		t.Fatalf("billing = %#v", billing)
	}
	if strings.Contains(text(result), "http") {
		t.Fatalf("billing text contains a link: %s", text(result))
	}
}
