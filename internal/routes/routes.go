package routes

import (
	"io/fs"
	"net/http"
	"regexp"

	"github.com/igolaizola/goilerplate/assets"
	"github.com/igolaizola/goilerplate/internal/api"
	"github.com/igolaizola/goilerplate/internal/app"
	"github.com/igolaizola/goilerplate/internal/content"
	"github.com/igolaizola/goilerplate/internal/handler"
	"github.com/igolaizola/goilerplate/internal/mcp"
	"github.com/igolaizola/goilerplate/internal/middleware"
)

var immutableAssetPathPattern = regexp.MustCompile(`^/?js/(?:.+\.[0-9a-f]{8}(?:\.min)?|shadcn-templ-[0-9a-f]{16})\.js$`)

func SetupRoutes(app *app.App) http.Handler {
	renderConfig := app.Cfg.Render()
	clientIPs := middleware.NewClientIPResolver(app.Cfg.TrustedProxyCIDRs)
	securityHeaderConfig := middleware.SecurityHeadersConfig{
		RobotsNoIndex: app.Cfg.RobotsNoIndex,
		S3Endpoint:    app.Cfg.S3Endpoint,
		UmamiHost:     app.Cfg.UmamiHost,
		PlausibleHost: app.Cfg.PlausibleHost,
	}
	securityHeaders := func(next http.Handler) http.Handler {
		return middleware.SecurityHeaders(securityHeaderConfig, next)
	}
	home := handler.NewHomeHandler()
	seo := handler.NewSEOHandler(app.BlogService, app.DocsService, app.Cfg.AppURL, content.Root, app.Cfg.RobotsNoIndex)
	legal := handler.NewLegalHandler(app.LegalService)
	blog := handler.NewBlogHandler(app.BlogService)
	newsletter := handler.NewNewsletterHandler(app.NewsletterService)
	docs := handler.NewDocsHandler(app.DocsService)
	auth := handler.NewAuthHandler(app.AuthService, app.UserService, app.SubscriptionService, app.Cfg)
	account := handler.NewAccountHandler(app.AuthService, app.UserService, app.FileService)

	profile := handler.NewProfileHandler(app.UserService)
	dashboard := handler.NewDashboardHandler()
	settings := handler.NewSettingsHandler(app.AuthService, app.APITokenService)
	apiTokens := handler.NewAPITokensHandler(app.APITokenService)
	billing := handler.NewBillingHandler(app.SubscriptionService, app.PaymentService)
	admin := handler.NewAdminHandler(app.AdminService)
	mux := http.NewServeMux()
	var assetHandler http.Handler
	if app.Cfg.IsDevelopment() {
		assetHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			http.FileServer(http.Dir("./assets")).ServeHTTP(w, r)
		})
	} else {
		sub, _ := fs.Sub(assets.AssetsFS, ".")
		fileServer := http.FileServer(http.FS(sub))
		assetHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if immutableAssetPathPattern.MatchString(r.URL.Path) {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
		})
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", middleware.Gzip(assetHandler)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /robots.txt", seo.Robots)
	mux.HandleFunc("GET /sitemap.xml", seo.Sitemap)
	mux.HandleFunc("GET /llms.txt", seo.LLMs)
	mux.HandleFunc("GET /{$}", home.HomePage)
	mux.HandleFunc("GET /blog", blog.ListPosts)
	mux.HandleFunc("GET /blog/{slug}", blog.ShowPost)
	mux.HandleFunc("GET /blog/tag/{tag}", blog.ListByTag)
	mux.HandleFunc("POST /newsletter/subscribe", newsletter.Subscribe)
	mux.HandleFunc("GET /docs", docs.ShowDocs)
	mux.HandleFunc("GET /docs.md", docs.ShowDocs)
	mux.HandleFunc("GET /docs/", docs.ShowDocs)
	mux.HandleFunc("GET /legal/{page}", legal.ShowPage)

	rateLimiter := middleware.RateLimitAuth(clientIPs)
	authEmailRateLimiter := middleware.RateLimitAuthEmail(clientIPs)
	mux.HandleFunc("GET /auth", middleware.RequireGuest(auth.AuthPage))
	mux.HandleFunc("GET /auth/password", middleware.RequireGuest(auth.PasswordPage))
	mux.HandleFunc("GET /auth/forgot-password", middleware.RequireGuest(auth.ForgotPasswordPage))
	mux.HandleFunc("GET /auth/forgot-password-sent", middleware.RequireGuest(auth.ForgotPasswordSentPage))
	mux.HandleFunc("GET /auth/magic-link-sent", middleware.RequireGuest(auth.MagicLinkSentPage))
	mux.HandleFunc("GET /auth/onboarding", middleware.RequireAuth(auth.OnboardingPage))
	mux.HandleFunc("GET /auth/google", rateLimiter(middleware.RequireGuest(auth.GoogleAuth)))
	mux.HandleFunc("GET /auth/google/callback", rateLimiter(auth.GoogleCallback))
	mux.HandleFunc("GET /auth/github", rateLimiter(middleware.RequireGuest(auth.GitHubAuth)))
	mux.HandleFunc("GET /auth/github/callback", rateLimiter(auth.GitHubCallback))
	mux.HandleFunc("GET /auth/magic-link/{token}", auth.VerifyMagicLink)
	mux.HandleFunc("GET /auth/forgot-password/{token}", auth.VerifyForgotPassword)
	mux.HandleFunc("GET /auth/verify-email-change/{token}", auth.VerifyEmailChange)
	mux.HandleFunc("POST /auth/magic-link", authEmailRateLimiter(middleware.RequireGuest(auth.SendMagicLink)))
	mux.HandleFunc("POST /auth/password", rateLimiter(middleware.RequireGuest(auth.PasswordAuth)))
	mux.HandleFunc("POST /auth/forgot-password", authEmailRateLimiter(middleware.RequireGuest(auth.ForgotPassword)))
	mux.HandleFunc("POST /auth/onboarding", middleware.RequireAuth(auth.CompleteOnboarding))
	mux.HandleFunc("POST /auth/logout", auth.Logout)
	mux.HandleFunc("POST /admin/impersonation/stop", admin.StopImpersonation)
	mux.HandleFunc("GET /app", middleware.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/app/dashboard", http.StatusSeeOther)
	}))
	mux.HandleFunc("GET /app/dashboard", middleware.RequireAuth(dashboard.DashboardPage))
	mux.HandleFunc("GET /app/settings", middleware.RequireAuth(settings.SettingsPage))
	mux.HandleFunc("DELETE /app/settings/sessions/{id}", middleware.RequireAuth(settings.RevokeSession))
	mux.HandleFunc("DELETE /app/settings/sessions", middleware.RequireAuth(settings.RevokeAllSessions))
	mux.HandleFunc("POST /app/settings/api-tokens", middleware.RequireAuth(apiTokens.Create))
	mux.HandleFunc("DELETE /app/settings/api-tokens/{id}", middleware.RequireAuth(apiTokens.Revoke))
	mux.HandleFunc("PATCH /app/profile/name", middleware.RequireAuth(profile.UpdateName))
	emailChanges := middleware.RateLimitUserEmailChanges()
	mux.HandleFunc("PATCH /app/account/email", middleware.RequireAuth(emailChanges(account.ChangeEmail)))
	mux.HandleFunc("POST /app/account/password", middleware.RequireAuth(account.ChangePassword))
	mux.HandleFunc("POST /app/account/avatar", middleware.RequireAuth(account.UploadAvatar))
	mux.HandleFunc("DELETE /app/account/avatar", middleware.RequireAuth(account.DeleteAvatar))
	mux.HandleFunc("POST /app/account/password/set", middleware.RequireAuth(account.SetPassword))
	mux.HandleFunc("DELETE /app/account/password", middleware.RequireAuth(account.RemovePassword))
	mux.HandleFunc("DELETE /app/account", middleware.RequireAuth(account.DeleteAccount))
	mux.HandleFunc("GET /app/billing", middleware.RequireAuth(billing.BillingPage))
	mux.HandleFunc("POST /app/billing/checkout", middleware.RequireAuth(billing.CreateCheckout))
	mux.HandleFunc("GET /app/billing/portal", middleware.RequireAuth(billing.CustomerPortal))
	adminRoute := func(next http.HandlerFunc) http.HandlerFunc {
		return middleware.RequireAuth(middleware.RequireAdmin(next))
	}
	mux.HandleFunc("GET /admin", adminRoute(admin.Dashboard))
	mux.HandleFunc("POST /admin/users/{userID}/sessions/revoke", adminRoute(admin.RevokeUserSessions))
	mux.HandleFunc("POST /admin/users/{userID}/impersonate", adminRoute(admin.StartImpersonation))
	mux.HandleFunc("POST /webhooks/payment", billing.Webhook)
	apiHandlers := api.Handlers{
		Meta:     api.NewMetaHandler(app.Cfg.SupportEmail),
		Auth:     api.NewAuthHandler(app.AuthService, app.UserService),
		Account:  api.NewAccountHandler(app.AuthService, app.UserService, app.FileService),
		Sessions: api.NewSessionsHandler(app.AuthService),
		Tokens:   api.NewAPITokensHandler(app.APITokenService),
		Billing:  api.NewBillingHandler(app.PaymentService),
		Admin:    api.NewAdminHandler(app.AdminService),
	}
	apiMiddleware := api.Middleware{
		RequireAuth:           middleware.RequireAuthAPI,
		RequireOnboarded:      middleware.RequireOnboardedAPI,
		RateLimitAuth:         rateLimiter,
		RateLimitAuthEmail:    authEmailRateLimiter,
		RateLimitEmailChanges: emailChanges,
		RequireAdmin:          middleware.RequireAdminAPI,
	}
	for _, route := range api.Routes(apiHandlers, apiMiddleware) {
		mux.HandleFunc(route.Pattern, route.Handler)
	}
	mcpServer := mcp.NewServer(mcp.Services{
		Users: app.UserService,
	})
	mux.Handle("/mcp", mcp.Handler(mcpServer))
	mux.HandleFunc("/api/", middleware.APINotFound)
	mux.HandleFunc("/{path...}", home.NotFoundPage)

	return middleware.Chain(
		mux,
		middleware.RenderConfig(renderConfig),
		middleware.NonceMiddleware,
		securityHeaders,
		middleware.RequestLogging(app.Cfg.LogHTTP, clientIPs),
		middleware.CORS(app.Cfg.CORSAllowedOrigins),
		middleware.CSRFProtection(app.Cfg.IsProduction(), clientIPs),
		middleware.AuthMiddleware(app.AuthService, app.UserService, app.SubscriptionService),
		middleware.APITokenAuth(app.APITokenService, app.UserService, app.SubscriptionService),
		middleware.BlockImpersonatedWrites,
		middleware.AdminContext(app.AdminService),
		middleware.WithURLPath,
	)
}
