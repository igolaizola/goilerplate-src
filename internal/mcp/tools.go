package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/igolaizola/goilerplate/internal/api"
	"github.com/igolaizola/goilerplate/internal/ctxkeys"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerTools registers the built-in tools. Register your own tools here,
// next to them: wrap the body in Read or Write, call your service, and return
// a struct the SDK turns into the output schema.
//
// Tools are a curated list for agents, not a copy of the JSON API. Keep
// destructive and money-moving actions out: checkout, billing management,
// account or workspace deletion, role changes, member removal, admin,
// passwords and email.
func registerTools(server *mcpsdk.Server, services Services) {
	tools := builtinTools{services: services}
	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "whoami",
		Title:       "Who am I",
		Description: "Returns the account this API token acts for: user id, name and email, and the token's name, scopes and expiry. Call it first to learn what the token may do. Needs the read scope.",
		Annotations: readOnly("Who am I"),
	}, Read(tools.whoami))
	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "get_billing",
		Title:       "Get billing",
		Description: "Returns the user's subscription: the plan, the subscription status, the resolved access state (free, trial, paid, grace or blocked) with trial and access end dates, and the plans that can be bought. It never starts a checkout or returns payment links. Needs the read scope.",
		Annotations: readOnly("Get billing"),
	}, Read(tools.getBilling))
}

func readOnly(title string) *mcpsdk.ToolAnnotations {
	return &mcpsdk.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: boolPointer(false)}
}

func boolPointer(value bool) *bool {
	return &value
}

type builtinTools struct {
	services Services
}

// NoInput is the input of tools without arguments.
type NoInput struct{}

// TokenInfo describes the personal API token of the caller.
type TokenInfo struct {
	Name      string     `json:"name" jsonschema:"the label the user gave the token"`
	Scopes    []string   `json:"scopes" jsonschema:"read, or read and write"`
	ExpiresAt *time.Time `json:"expires_at" jsonschema:"when the token stops working, null for never"`
}

// WhoAmI is the output of whoami.
type WhoAmI struct {
	User  api.User  `json:"user"`
	Token TokenInfo `json:"token"`
}

func (w WhoAmI) Summary() string {
	summary := fmt.Sprintf("Signed in as %s (%s) with the token %q and the scopes %s.", w.User.Name, w.User.Email, w.Token.Name, strings.Join(w.Token.Scopes, " and "))
	return summary
}

func (t builtinTools) whoami(_ context.Context, caller Caller, _ NoInput) (WhoAmI, error) {
	output := WhoAmI{
		User: api.NewUser(caller.User),
		Token: TokenInfo{
			Name:      caller.Token.Name,
			Scopes:    caller.Token.ScopeList(),
			ExpiresAt: caller.Token.ExpiresAt,
		},
	}
	return output, nil
}

// Billing is the output of get_billing.
type Billing struct {
	api.Billing
}

func (b Billing) Summary() string {
	if b.Access == nil {
		return "No subscription yet."
	}
	return fmt.Sprintf("Plan %s, access state %s.", b.Access.PlanID, b.Access.State)
}

func (t builtinTools) getBilling(ctx context.Context, _ Caller, _ NoInput) (Billing, error) {
	return Billing{Billing: api.NewBilling(ctxkeys.Subscription(ctx))}, nil
}
