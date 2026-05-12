package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"
	httpHandler "zaza/internal/handler/http"
	chatInfra "zaza/internal/infrastructure/chat"
	"zaza/internal/pkg/currency"
	"zaza/internal/pkg/mailer"
	"zaza/internal/infrastructure/notification"
	"zaza/internal/pkg/midtrans"
	"zaza/internal/pkg/logistics/biteship"
	"zaza/internal/pkg/s3"
	"zaza/internal/pkg/search"
	"zaza/internal/pkg/resilience"
	postgresRepo "zaza/internal/repository/postgres"
	redisRepo "zaza/internal/repository/redis"
	"zaza/internal/pkg/telemetry"
	"zaza/internal/pkg/worker"
	"zaza/internal/usecase"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Run menginisialisasi seluruh dependency dan menjalankan HTTP server.
// Mendukung graceful shutdown via SIGINT/SIGTERM.
func Run() error {
	cfg := config.Load()

	// 1. Initialize OpenTelemetry Tracer (Phase 4)
	otelShutdown, err := telemetry.InitTracer(cfg.OtelServiceID)
	if err != nil {
		slog.Error("Failed to initialize OpenTelemetry", "error", err)
		// We continue anyway; observability should not block core app startup
	}
	defer func() {
		if otelShutdown != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := otelShutdown(ctx); err != nil {
				slog.Error("Failed to shutdown OpenTelemetry", "error", err)
			}
		}
	}()

	// 2. Database connections
	db, err := database.NewPostgres(cfg)
	if err != nil {
		return fmt.Errorf("bootstrap.Run: postgres init failed: %w", err)
	}

	rdb := database.NewRedis(cfg)

	mgo, err := database.NewMongo(cfg.MongoURI)
	if err != nil {
		return fmt.Errorf("bootstrap.Run: mongo init failed: %w", err)
	}

	defer func() {
		slog.Info("Closing database connections...")
		db.Close()
		rdb.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		mgo.Disconnect(ctx)
	}()

	// Inisialisasi GORM menggunakan connection *sql.DB yang sudah ada
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		// MED-04: Production-tuned GORM configuration.
		// Silent logger prevents flooding stdout with SQL at 500K DAU scale.
		Logger:                 gormlogger.Default.LogMode(gormlogger.Silent),
		PrepareStmt:            true,  // Cache prepared statements for repeated queries
		SkipDefaultTransaction: true,  // ~30% write performance improvement for non-tx operations
	})
	if err != nil {
		return fmt.Errorf("bootstrap.Run: gorm init failed: %w", err)
	}

	// ---------------------------------------------------------
	// WIRING MODULES (Clean Architecture)
	// ---------------------------------------------------------

	// Mailer
	resendMail := mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail)
	mail := mailer.NewMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPEmail, cfg.SMTPPassword)

	// Repositories
	authRepo := postgresRepo.NewAuthRepository(db)
	productRepo := postgresRepo.NewProductRepository(gormDB)
	cartRepo := redisRepo.NewCartRepository(rdb)
	bannerRepo := postgresRepo.NewBannerRepository(db)
	playerRepo := postgresRepo.NewPlayerRepository(db)
	addrRepo := postgresRepo.NewAddressRepository(gormDB)
	orderRepo := postgresRepo.NewOrderRepository(gormDB)
	reviewRepo := postgresRepo.NewReviewRepository(gormDB)
	voucherRepo := postgresRepo.NewVoucherRepository(db)
	localeRepo := postgresRepo.NewLocaleRepository(db)
	wishlistRepo := postgresRepo.NewWishlistRepository(db)
	notifRepo := postgresRepo.NewNotificationRepository(db)
	chatRepo := postgresRepo.NewChatRepository(db)
	taxConfigRepo := postgresRepo.NewTaxConfigRepository(gormDB)
	broadcastRepo := postgresRepo.NewBroadcastRepository(gormDB)
	broadcastTemplateRepo := postgresRepo.NewBroadcastTemplateRepository(gormDB)
	refundRepo := postgresRepo.NewRefundRepository(gormDB)
	storeSettingsRepo := postgresRepo.NewStoreSettingsRepository(db)
	reportRepo := postgresRepo.NewReportRepository(db)
	newsletterRepo := postgresRepo.NewNewsletterRepository(gormDB)
	supportRepo := postgresRepo.NewSupportRepository(gormDB)
	pushRepo := postgresRepo.NewPushRepository(gormDB)
	affiliateRepo := postgresRepo.NewAffiliateRepository(gormDB)

	// Search (Elasticsearch)
	searchRepo, err := search.NewElasticsearchRepository(cfg)
	if err != nil {
		// Log error but continue (search will fallback to DB if repo is nil)
		slog.Error("Failed to initialize Elasticsearch repository", "error", err)
	}

	// Infrastructure (Chat & Notifications)
	chatHub := chatInfra.NewHub(nil)
	chatPubSub := chatInfra.NewRedisPubSub(rdb, chatHub)
	notifSSEHub := notification.NewHub()
	notifWSHub := notification.NewWSHub()
	pushSvc := notification.NewWebPushService(cfg, pushRepo)

	// Usecases
	authUC := usecase.NewAuthUsecase(authRepo, rdb, mgo, cfg.JWTSecret, cfg.GoogleClientID, resendMail, cfg)
	productUC := usecase.NewProductUsecase(productRepo, searchRepo, rdb)
	cartUC := usecase.NewCartUsecase(cartRepo, productRepo)
	bannerUC := usecase.NewBannerUsecase(bannerRepo)
	playerUC := usecase.NewPlayerUsecase(playerRepo)
	addrUC := usecase.NewAddressUsecase(addrRepo)
	voucherUC := usecase.NewVoucherUsecase(voucherRepo, authRepo, rdb)
	localeUC := usecase.NewLocaleUsecase(localeRepo)
	wishlistUC := usecase.NewWishlistUsecase(wishlistRepo)
	notifUC := usecase.NewNotificationUsecase(notifRepo, authRepo, rdb, resendMail, orderRepo, notifSSEHub, pushSvc, pushRepo)
	chatUC := usecase.NewChatUsecase(chatRepo, chatPubSub)
	taxConfigUC := usecase.NewTaxConfigUsecase(taxConfigRepo)
	broadcastTemplateUC := usecase.NewBroadcastTemplateUsecase(broadcastTemplateRepo)
	broadcastUC := usecase.NewBroadcastUsecase(broadcastRepo, broadcastTemplateRepo, authRepo, newsletterRepo, resendMail)
	storeSettingsUC := usecase.NewStoreSettingsUsecase(storeSettingsRepo)
	reportUC := usecase.NewReportUsecase(reportRepo, rdb)
	newsletterUC := usecase.NewNewsletterUsecase(newsletterRepo, authRepo, resendMail)
	supportUC := usecase.NewSupportUsecase(supportRepo, resendMail)
	affiliateUC := usecase.NewAffiliateUsecase(affiliateRepo, authRepo, orderRepo)
	// Domain-Specific Services / Clients
	// 5. External Services with Resilience (Phase 4)
	midtransCB := resilience.NewCircuitBreaker("midtrans_api", 5, 30*time.Second)
	biteshipCB := resilience.NewCircuitBreaker("biteship_api", 5, 30*time.Second)

	paymentGateway := midtrans.NewClient(cfg.MidtransServerKey, cfg.MidtransIsProduction, midtransCB)
	biteshipClient := biteship.NewBiteshipClient(cfg.BiteshipAPIKey, cfg.BiteshipBaseURL, biteshipCB)

	refundUC := usecase.NewRefundUsecase(refundRepo, orderRepo, notifUC, paymentGateway)

	// Wire Chat Hub callback back to Usecase (Async Persist)
	chatHub.SetOnMessage(func(msg *entity.ChatMessage) {
		chatUC.SaveMessageAsync(msg)
	})


	// Advanced Usecases
	paymentUC := usecase.NewPaymentUsecase(orderRepo, productRepo, cartRepo, rdb, resendMail, paymentGateway, nil, cfg.FrontendURL)
	orderUC := usecase.NewOrderUsecase(orderRepo, addrRepo, cartRepo, productRepo, paymentUC, biteshipClient, notifUC, authRepo, reviewRepo, rdb, resendMail, storeSettingsRepo, affiliateUC, cfg.FrontendURL)
	reviewUC := usecase.NewReviewUsecase(reviewRepo, orderRepo, productRepo, rdb)
	logisticsUC := usecase.NewLogisticsUsecase(biteshipClient)
	checkoutUC := usecase.NewCheckoutUsecase(rdb, orderRepo, addrRepo, cartRepo, productRepo, biteshipClient, paymentGateway, authRepo, voucherUC, taxConfigRepo, storeSettingsRepo, cfg)
	currencySvc := currency.NewService(cfg.ExchangeRateAPIKey, rdb)

	// Logistic Workflow
	s3Client := s3.NewClient(cfg)
	logisticWorkflowUC := usecase.NewLogisticWorkflowUsecase(orderRepo, authRepo, biteshipClient, s3Client, notifUC, cfg)
	
	// Wire checkoutUC back into paymentUC
	usecase.SetCheckoutUsecase(paymentUC, checkoutUC)

	// Wire orderUC into paymentUC for auto auto-allocation of biteship
	usecase.SetOrderUsecase(paymentUC, orderUC)

	// Handlers
	authHdl := httpHandler.NewAuthHandler(authUC, cfg.FrontendURL)
	productHdl := httpHandler.NewProductHandler(productUC)
	cartHdl := httpHandler.NewCartHandler(cartUC)
	bannerHdl := httpHandler.NewBannerHandler(bannerUC)
	playerHdl := httpHandler.NewPlayerHandler(playerUC)
	addrHdl := httpHandler.NewAddressHandler(addrUC)
	orderHdl := httpHandler.NewOrderHandler(orderUC)
	paymentHdl := httpHandler.NewPaymentHandler(paymentUC)
	reviewHdl := httpHandler.NewReviewHandler(reviewUC)
	logisticsHdl := httpHandler.NewLogisticsHandler(logisticsUC)
	checkoutHdl := httpHandler.NewCheckoutHandler(checkoutUC)
	voucherHdl := httpHandler.NewVoucherHandler(voucherUC)
	chatHdl := httpHandler.NewChatHandler(chatHub, chatUC, cfg.JWTSecret)
	localeHdl := httpHandler.NewLocaleHandler(localeUC)
	wishlistHdl := httpHandler.NewWishlistHandler(wishlistUC)
	notifHdl := httpHandler.NewNotificationHandler(notifUC, notifWSHub, cfg.JWTSecret)
	currencyHdl := httpHandler.NewCurrencyHandler(currencySvc)
	webhookHdl := httpHandler.NewWebhookHandler(cfg, orderUC, authUC)
	uploadHdl := httpHandler.NewUploadHandler(cfg, s3Client)
	taxConfigHdl := httpHandler.NewAdminTaxHandler(taxConfigUC)
	broadcastTemplateHdl := httpHandler.NewBroadcastTemplateHandler(broadcastTemplateUC)
	broadcastHdl := httpHandler.NewBroadcastHandler(broadcastUC)
	refundHdl := httpHandler.NewRefundHandler(refundUC)
	storeSettingsHdl := httpHandler.NewStoreSettingsHandler(storeSettingsUC)
	reportHdl := httpHandler.NewReportHandler(reportUC)
	logisticWorkflowHdl := httpHandler.NewLogisticWorkflowHandler(logisticWorkflowUC)
	newsletterHdl := httpHandler.NewNewsletterHandler(newsletterUC)
	supportHdl := httpHandler.NewSupportHandler(supportUC)
	affiliateHdl := httpHandler.NewAffiliateHandler(affiliateUC)

	// SETUP ROUTER
	router := NewRouter(cfg, authHdl, productHdl, cartHdl, bannerHdl, playerHdl,
		addrHdl, orderHdl, paymentHdl, reviewHdl, logisticsHdl, checkoutHdl,
		localeHdl, wishlistHdl, voucherHdl, notifHdl, chatHdl, currencyHdl, 
		webhookHdl, uploadHdl, taxConfigHdl, broadcastHdl, broadcastTemplateHdl, 
		refundHdl, storeSettingsHdl, reportHdl, logisticWorkflowHdl, newsletterHdl, supportHdl, affiliateHdl, rdb, mgo, db)


	// ---------------------------------------------------------
	// CONFIGURE SERVER
	// ---------------------------------------------------------
	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.AppPort),
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,  // LOW-06: Additional Slowloris mitigation
		WriteTimeout:      60 * time.Second, // Protection against Slowloris (HIGH-05)
		IdleTimeout:       120 * time.Second,
	}

	// Start background workers
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	go worker.StartOrderDeliveryCompletionWorker(workerCtx, orderRepo, mail, cfg.FrontendURL, cfg.JWTSecret, mgo)

	// Logistics Worker: Auto-reassign stale tasks every 5 seconds
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-workerCtx.Done():
				return
			case <-ticker.C:
				if err := logisticWorkflowUC.AutoReassignStaleOrders(workerCtx); err != nil {
					slog.Error("LogisticsWorker: failed to reassign stale orders", "error", err)
				}
			}
		}
	}()

	// Start WebSocket Hub event loop
	go chatHub.Run()

	// Start Redis Pub/Sub subscriber (enables horizontal scaling)
	go chatPubSub.Subscribe(workerCtx)

	// Phase 4: Start Email Worker (Reliable background delivery)
	emailWorker := worker.NewEmailWorker(rdb, resendMail)
	go emailWorker.Start(workerCtx)

	// Audit #9: Start Search Worker (Reliable ES sync)
	searchWorker := worker.NewSearchWorker(rdb, searchRepo)
	go searchWorker.Start(workerCtx)

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("Server is starting",
			"port", cfg.AppPort,
			"env", cfg.AppEnv,
			"version", cfg.AppVersion,
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("bootstrap.Run: server error: %w", err)
	case sig := <-quit:
		slog.Info("Shutdown signal received", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			server.Close()
			return fmt.Errorf("bootstrap.Run: could not stop server gracefully: %w", err)
		}
	}

	slog.Info("Server exited gracefully")
	return nil
}
