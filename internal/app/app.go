package app

import (
	"fmt"

	"github.com/igolaizola/goilerplate/internal/brand"
	"github.com/igolaizola/goilerplate/internal/config"
	"github.com/igolaizola/goilerplate/internal/content"
	"github.com/igolaizola/goilerplate/internal/db"
	"github.com/igolaizola/goilerplate/internal/repository"
	"github.com/igolaizola/goilerplate/internal/service"
	"github.com/igolaizola/goilerplate/internal/service/mailer"
	"github.com/igolaizola/goilerplate/internal/service/newsletter"
	"github.com/igolaizola/goilerplate/internal/service/payment"
	"github.com/igolaizola/goilerplate/internal/storage"
	"github.com/jmoiron/sqlx"
)

type App struct {
	Cfg                 *config.Config
	DB                  *sqlx.DB
	AuthService         *service.AuthService
	UserService         *service.UserService
	EmailService        *service.EmailService
	LegalService        *service.LegalService
	NewsletterService   *service.NewsletterService
	BlogService         *service.BlogService
	DocsService         *service.DocsService
	FileService         *service.FileService
	SubscriptionService *service.SubscriptionService
	AdminService        *service.AdminService
	PaymentService      payment.Provider
	WorkspaceService    *service.WorkspaceService
	APITokenService     *service.APITokenService
}

func New(cfg *config.Config) (*App, error) {
	database, err := db.Init(cfg.DBConnection)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}
	initialized := false
	defer func() {
		if !initialized {
			_ = database.Close()
		}
	}()
	err = db.RunMigrations(database.DB)
	if err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	users := repository.NewUserRepository(database)
	tokens := repository.NewTokenRepository(database)
	sessions := repository.NewSessionRepository(database)
	files := repository.NewFileRepository(database)
	subscriptions := repository.NewSubscriptionRepository(database)
	adminEvents := repository.NewAdminRepository(database)
	newsletterSubscribers := repository.NewNewsletterRepository(database)
	workspaces := repository.NewWorkspaceRepository(database)
	members := repository.NewWorkspaceMemberRepository(database)
	invitations := repository.NewWorkspaceInvitationRepository(database)
	workspaceAuditEvents := repository.NewWorkspaceAuditRepository(database)
	mailProvider, err := mailer.NewProvider(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize mail provider: %w", err)
	}
	email := service.NewEmailService(mailProvider, cfg.AppURL, brand.Name)
	fileStorage, err := storage.NewS3Storage(storage.S3Config{
		Region: cfg.S3Region, Bucket: cfg.S3Bucket,
		AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, Endpoint: cfg.S3Endpoint,
		PresignExpiryPublic: cfg.S3PresignExpiryPublic, PresignExpiryPrivate: cfg.S3PresignExpiryPrivate,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize storage: %w", err)
	}
	fileService := service.NewFileService(files, fileStorage)
	subscriptionService := service.NewSubscriptionService(subscriptions, adminEvents)
	workspaceService := service.NewWorkspaceService(
		workspaces, members, invitations, workspaceAuditEvents, users,
		subscriptionService, email,
	)
	newsletterProvider, err := newsletter.NewProvider(cfg, newsletterSubscribers)
	if err != nil {
		return nil, fmt.Errorf("initialize newsletter provider: %w", err)
	}
	newsletterService := service.NewNewsletterService(newsletterProvider)
	paymentProvider, err := payment.NewProvider(cfg, subscriptionService)
	if err != nil {
		return nil, fmt.Errorf("initialize payment provider: %w", err)
	}
	auth := service.NewAuthService(
		users, tokens, sessions, workspaceService, email,
		cfg.IsProduction(), cfg.SessionExpiry, cfg.TokenEmailVerifyExpiry,
		cfg.TokenPasswordResetExpiry, cfg.TokenEmailChangeExpiry, cfg.TokenMagicLinkExpiry,
	)
	userService := service.NewUserService(users,
		fileService,
		email, workspaceService,
	)
	apiTokenService := service.NewAPITokenService(repository.NewAPITokenRepository(database), workspaceService)
	auth.UseAPITokens(apiTokenService)
	application := &App{
		Cfg: cfg, DB: database, AuthService: auth, UserService: userService,
		EmailService:        email,
		LegalService:        service.NewLegalService(content.Root),
		NewsletterService:   newsletterService,
		BlogService:         service.NewBlogService(content.Root),
		DocsService:         service.NewDocsService(content.Root),
		FileService:         fileService,
		SubscriptionService: subscriptionService,
		AdminService:        service.NewAdminService(adminEvents, users, auth, cfg.AdminEmails),
		PaymentService:      paymentProvider,
		WorkspaceService:    workspaceService,
		APITokenService:     apiTokenService,
	}
	initialized = true
	return application, nil
}

func (a *App) Close() error {
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}
