package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/handlers"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/bootstrap"
	"github.com/metamedica/metamedica-auth-go/internal/client/dynamodb"
	ebclient "github.com/metamedica/metamedica-auth-go/internal/client/eventbridge"
	"github.com/metamedica/metamedica-auth-go/internal/client/valkey"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/handler"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/outbox"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	dynamodbrepo "github.com/metamedica/metamedica-auth-go/internal/repository/dynamodb"
	valkeyrepo "github.com/metamedica/metamedica-auth-go/internal/repository/valkey"
	"github.com/metamedica/metamedica-auth-go/internal/session"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
	"github.com/metamedica/metamedica-auth-go/internal/worker"
)

// dynamoDBUoWFactory implements the UnitOfWorkFactory for DynamoDB.
type dynamoDBUoWFactory struct {
	dbClient  *dynamodb.Client
	tableName string
}

func (f *dynamoDBUoWFactory) New(ctx context.Context) (repository.UnitOfWork, error) {
	return dynamodbrepo.NewUnitOfWork(f.dbClient.Client, f.tableName), nil
}

func main() {
	// Load configuration
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize Valkey client
	valkeyClient, err := valkey.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Valkey client: %v", err)
	}

	// Initialize EventBridge client
	ebClient, err := ebclient.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize EventBridge client: %v", err)
	}

	// Initialize DynamoDB client
	dynamodbClient, err := dynamodb.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize DynamoDB client: %v", err)
	}

	// Initialize CryptoUtil
	if cfg.MFASecretEncryptionKey == "" {
		log.Fatalf("MFA_SECRET_ENCRYPTION_KEY must be set")
	}
	key, err := hex.DecodeString(cfg.MFASecretEncryptionKey)
	if err != nil {
		log.Fatalf("Failed to decode MFA_SECRET_ENCRYPTION_KEY: %v", err)
	}
	cryptoUtil, err := crypto.NewCryptoUtil(key)
	if err != nil {
		log.Fatalf("Failed to initialize crypto util: %v", err)
	}

	// Create UnitOfWork factory
	uowFactory := &dynamoDBUoWFactory{dbClient: dynamodbClient, tableName: cfg.DynamoDBTableName}

	// Initialize Repositories
	authCodeStore := valkeyrepo.NewAuthCodeValkeyRepository(valkeyClient)
	tokenStore := valkeyrepo.NewTokenReferenceStore(valkeyClient)
	clientRepo := dynamodbrepo.NewDynamoDBClientRepository(dynamodbClient.Client, nil, cfg.DynamoDBTableName)
	userRepo := dynamodbrepo.NewDynamoDBUserRepository(dynamodbClient.Client, nil, cfg.DynamoDBTableName)
	consentRepo := dynamodbrepo.NewDynamoDBConsentRepository(dynamodbClient.Client, nil, cfg.DynamoDBTableName)
	rateLimiterRepo := valkeyrepo.NewValkeyRateLimiter(valkeyClient.Client)
	permissionCache := valkeyrepo.NewPermissionCacheRepository(valkeyClient)

	// Initialize Rate Limiter Middlewares
	loginRateLimiter := middleware.RateLimiterMiddleware(rateLimiterRepo, &cfg.RateLimiterLogin, cfg)
	tokenRateLimiter := middleware.RateLimiterMiddleware(rateLimiterRepo, &cfg.RateLimiterToken, cfg)
	globalRateLimiter := middleware.RateLimiterMiddleware(rateLimiterRepo, &cfg.RateLimiterGlobal, cfg)

	// Initialize Services
	sessionManager := session.NewManager(valkeyClient.Client)
	userSessionManager := session.NewUserSessionManager(valkeyClient.Client, cfg.AppEnv)
	consentService := usecase.NewConsentService(consentRepo)
	authCodeService := usecase.NewAuthorizationCodeService(authCodeStore, clientRepo, consentService, 10*time.Minute)
	otpService := usecase.NewOTPService()
	eventPublisher := usecase.NewOutboxEventPublisher()
	tokenGenerator := usecase.NewReferenceTokenGenerator()
	idTokenGenerator := usecase.NewIDTokenGenerator(cfg)

	// Initialize Use Cases
	accessTokenRepo := valkeyrepo.NewAccessTokenRepository(valkeyClient)
	tokenService := usecase.NewTokenService(
		authCodeService,
		userRepo,
		clientRepo,
		tokenStore,
		accessTokenRepo,
		tokenGenerator,
		eventPublisher,
		uowFactory,
		permissionCache,
		idTokenGenerator,
	)

	// Initialize Use Cases
	logAuditorService := usecase.NewLogAuditorService(uowFactory, cfg.AuditLogSignatureKey, cfg.MasterTenantID)
	userService := usecase.NewUserService(uowFactory, authCodeService, otpService, eventPublisher, cryptoUtil, logAuditorService, permissionCache, tokenService, cfg.MasterTenantID, cfg.PasswordSetupTimeout, cfg.PasswordResetTimeout)
	tenantService := usecase.NewTenantService(uowFactory, eventPublisher, logAuditorService, cfg.MasterTenantID)
	roleService := usecase.NewRoleService(uowFactory, eventPublisher, cfg.MasterTenantID)
	clientService := usecase.NewClientService(uowFactory, logAuditorService, cfg.MasterTenantID, tokenService, eventPublisher)
	groupService := usecase.NewGroupService(uowFactory, eventPublisher, cfg.MasterTenantID)
	// Initialize Controllers
	userController := controller.NewUserController(userService, roleService, groupService)
	tenantController := controller.NewTenantController(tenantService)
	roleController := controller.NewRoleController(roleService)
	clientController := controller.NewClientController(clientService)
	groupController := controller.NewGroupController(groupService)
	tokenController := controller.NewTokenController(tokenService, authCodeService, cfg.AppEnv)
	authController := controller.NewAuthController(authCodeService, clientRepo)
	loginController := controller.NewLoginController(
		userService,
		authCodeService,
		tokenService,
		roleService,
		groupService,
		sessionManager,
		userSessionManager,
		clientRepo,
		cfg.AppEnv,
	)
	introspectionController := controller.NewIntrospectionController(tokenService)
	sessionController := controller.NewSessionController(tokenService, userService, roleService, groupService, cfg)
	consentController := controller.NewConsentController(clientRepo, consentService, userSessionManager, authCodeService)
	auditLogController := controller.NewAuditLogController(logAuditorService)
	setupPasswordController := controller.NewSetupPasswordController(userService)
	passwordResetController := controller.NewPasswordResetController(userService)

	// Initialize Smart Controller
	baseURL := "http://localhost:8080" // This should ideally be from config
	smartController := controller.NewSmartController(cfg, baseURL)

	// Initialize Handlers and Register Routes
	mainRouter := mux.NewRouter()

	mainRouter.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Resource not found"), apperror.ErrCodeValidation))
	})
	mainRouter.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Method not allowed"), apperror.ErrCodeValidation))
	})

	// Apply global middlewares for DDoS protection
	mainRouter.Use(globalRateLimiter)
	mainRouter.Use(maxBytesMiddleware)

	authMiddleware := middleware.NewAuthMiddleware(tokenService, userService)

	authHandler := handler.NewAuthHandler(authController)
	loginHandler := handler.NewLoginHandler(loginController, authHandler, loginRateLimiter) // Keep loginHandler, it's used by authHandler
	consentHandler := handler.NewConsentHandler(consentController)

	userHandler := handler.NewUserHandler(userController, authMiddleware)
	tenantHandler := handler.NewTenantHandler(tenantController, authMiddleware)
	roleHandler := handler.NewRoleHandler(roleController)
	clientHandler := handler.NewClientHandler(clientController, authMiddleware)
	tokenHandler := handler.NewTokenHandler(tokenController, tokenRateLimiter) // Pass tokenRateLimiter
	introspectionHandler := handler.NewIntrospectionHandler(introspectionController, authMiddleware)
	sessionHandler := handler.NewSessionHandler(sessionController)
	smartHandler := handler.NewSmartHandler(smartController)
	groupHandler := handler.NewGroupHandler(groupController, authMiddleware)
	auditLogHandler := handler.NewAuditLogHandler(auditLogController, authMiddleware)
	setupPasswordHandler := handler.NewSetupPasswordHandler(setupPasswordController)
	passwordResetHandler := handler.NewPasswordResetHandler(passwordResetController)
	docsHandler := handler.NewDocsHandler()

	userHandler.RegisterRoutes(mainRouter)
	tenantHandler.RegisterRoutes(mainRouter)
	roleHandler.RegisterRoutes(mainRouter)
	clientHandler.RegisterRoutes(mainRouter)
	tokenHandler.RegisterRoutes(mainRouter) // Uncommented
	introspectionHandler.RegisterRoutes(mainRouter)
	loginHandler.RegisterRoutes(mainRouter) // Uncommented
	authHandler.RegisterRoutes(mainRouter)
	sessionHandler.RegisterRoutes(mainRouter)
	smartHandler.RegisterRoutes(mainRouter)
	consentHandler.RegisterRoutes(mainRouter)
	groupHandler.RegisterRoutes(mainRouter)
	// groupHandler.RegisterRoutes(mainRouter) // Removed duplicate
	setupPasswordHandler.RegisterRoutes(mainRouter)
	passwordResetHandler.RegisterRoutes(mainRouter)
	docsHandler.RegisterRoutes(mainRouter)

	// API v1 routes
	// TODO: Add authentication middleware to this sub-router
	apiV1Router := mainRouter.PathPrefix("/api/v1").Subrouter()
	auditLogHandler.RegisterRoutes(apiV1Router)

	// Static file server
	staticDir := "./web/static/"
	mainRouter.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Start Outbox Publisher in a goroutine
	outboxRepo := dynamodbrepo.NewDynamoDBOutputboxRepository(dynamodbClient.Client, nil, cfg.DynamoDBTableName) // Read-only repo for publisher
	ebPublisher := outbox.NewEventBridgeOutboxPublisher(outboxRepo, ebClient)
	go ebPublisher.PublishEvents(context.Background(), 5*time.Second, 10)

	// Start Audit Log Processor worker in a goroutine
	auditLogRepo := dynamodbrepo.NewAuditLogRepository(dynamodbClient.Client, cfg.DynamoDBTableName)
	auditLogWorker := worker.NewAuditLogProcessor(uowFactory, auditLogRepo, log.Default(), cfg.AuditLogSignatureKey)
	go auditLogWorker.Run(context.Background())

	// Execute System Bootstrap
	// Create a background context for bootstrap operations
	bootstrapCtx := context.Background()
	if err := bootstrap.Run(bootstrapCtx, userService, clientService, tenantService, roleService, cfg); err != nil {
		log.Printf("WARNING: Bootstrap failed: %v", err)
		// We choose not to crash the app, just log the warning
	}

	// CORS configuration
	corsOrigins := handlers.AllowedOrigins([]string{"http://localhost:5173"})
	corsHeaders := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	corsMethods := handlers.AllowedMethods([]string{"GET", "POST", "PUT", "HEAD", "OPTIONS", "PATCH", "DELETE"})
	corsCredentials := handlers.AllowCredentials()

	// Apply CORS middleware to the main router
	corsHandler := handlers.CORS(corsOrigins, corsHeaders, corsMethods, corsCredentials)(mainRouter)

	// Start HTTP Server with timeouts
	port := 8080 // You can make this configurable
	log.Printf("Starting HTTP server on port %d", port)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      corsHandler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}

	log.Println("Application started successfully. All clients initialized.")
}

// maxBytesMiddleware limits the size of the request body to 1MB.
func maxBytesMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
		next.ServeHTTP(w, r)
	})
}
