package routes

import (
	"net/http"

	"github.com/igolaizola/goilerplate/internal/api"
	"github.com/igolaizola/goilerplate/internal/app"
	"github.com/igolaizola/goilerplate/internal/mcp"
	"github.com/igolaizola/goilerplate/internal/middleware"
)

// SetupRoutes serves the JSON API of a headless project. There are no pages:
// GET / names the project, and every unknown path answers the JSON 404.
func SetupRoutes(app *app.App) http.Handler {
	clientIPs := middleware.NewClientIPResolver(app.Cfg.TrustedProxyCIDRs)
	securityHeaderConfig := middleware.SecurityHeadersConfig{
		RobotsNoIndex: app.Cfg.RobotsNoIndex,
	}
	securityHeaders := func(next http.Handler) http.Handler {
		return middleware.SecurityHeaders(securityHeaderConfig, next)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /{$}", api.Root)

	rateLimiter := middleware.RateLimitAuth(clientIPs)
	authEmailRateLimiter := middleware.RateLimitAuthEmail(clientIPs)
	emailChanges := middleware.RateLimitUserEmailChanges()
	// API and MCP invitations share one budget.
	invitationLimiter := middleware.NewWorkspaceInvitationLimiter()
	oauth := api.NewOAuthHandler(app.AuthService, app.Cfg)
	mux.HandleFunc("GET /auth/google", rateLimiter(oauth.GoogleAuth))
	mux.HandleFunc("GET /auth/google/callback", rateLimiter(oauth.GoogleCallback))
	mux.HandleFunc("GET /auth/github", rateLimiter(oauth.GitHubAuth))
	mux.HandleFunc("GET /auth/github/callback", rateLimiter(oauth.GitHubCallback))
	mux.HandleFunc("POST /webhooks/payment", api.PaymentWebhook(app.PaymentService))

	apiHandlers := api.Handlers{
		Meta:        api.NewMetaHandler(app.Cfg.SupportEmail),
		Auth:        api.NewAuthHandler(app.AuthService, app.UserService, app.WorkspaceService),
		Account:     api.NewAccountHandler(app.AuthService, app.UserService, app.FileService),
		Sessions:    api.NewSessionsHandler(app.AuthService),
		Tokens:      api.NewAPITokensHandler(app.APITokenService),
		Billing:     api.NewBillingHandler(app.PaymentService, app.WorkspaceService),
		Admin:       api.NewAdminHandler(app.AdminService),
		Workspaces:  api.NewWorkspaceHandler(app.WorkspaceService),
		Invitations: api.NewWorkspaceInvitationHandler(app.WorkspaceService),
	}
	apiMiddleware := api.Middleware{
		RequireAuth:           middleware.RequireAuthAPI,
		RequireOnboarded:      middleware.RequireOnboardedAPI,
		RateLimitAuth:         rateLimiter,
		RateLimitAuthEmail:    authEmailRateLimiter,
		RateLimitEmailChanges: emailChanges,
		RequireAdmin:          middleware.RequireAdminAPI,
		Workspace: func(next http.HandlerFunc) http.HandlerFunc {
			return middleware.RequireOnboardedAPI(middleware.WithWorkspaceAPI(app.WorkspaceService, app.SubscriptionService)(next))
		},
		RateLimitInvitations: middleware.RateLimitWorkspaceInvitations(invitationLimiter),
	}
	for _, route := range api.Routes(apiHandlers, apiMiddleware) {
		mux.HandleFunc(route.Pattern, route.Handler)
	}
	mcpServer := mcp.NewServer(mcp.Services{
		Users:         app.UserService,
		Workspaces:    app.WorkspaceService,
		Subscriptions: app.SubscriptionService,
		Invitations:   invitationLimiter,
	})
	mux.Handle("/mcp", mcp.Handler(mcpServer))
	mux.HandleFunc("/", middleware.APINotFound)

	return middleware.Chain(
		mux,
		securityHeaders,
		middleware.RequestLogging(app.Cfg.LogHTTP, clientIPs),
		middleware.CORS(app.Cfg.CORSAllowedOrigins),
		middleware.CSRFProtection(app.Cfg.IsProduction(), clientIPs),
		middleware.AuthMiddleware(app.AuthService, app.UserService),
		middleware.APITokenAuth(app.APITokenService, app.UserService),
		middleware.BlockImpersonatedWrites,
		middleware.AdminContext(app.AdminService),
	)
}
