package bootstrap

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"zaza/internal/config"
	"zaza/internal/middleware"
	httpHandler "zaza/internal/handler/http"
	newMiddleware "zaza/internal/handler/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.mongodb.org/mongo-driver/mongo"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	_ "zaza/docs"
)

// NewRouter membuat dan mengkonfigurasi HTTP router dengan semua middleware dan rute.
func NewRouter(
	cfg *config.Config,
	authHdl *httpHandler.AuthHandler,
	prodHdl *httpHandler.ProductHandler,
	cartHdl *httpHandler.CartHandler,
	bannerHdl *httpHandler.BannerHandler,
	playerHdl *httpHandler.PlayerHandler,
	addrHdl *httpHandler.AddressHandler,
	orderHdl *httpHandler.OrderHandler,
	paymentHdl *httpHandler.PaymentHandler,
	reviewHdl *httpHandler.ReviewHandler,
	logisticsHdl *httpHandler.LogisticsHandler,
	checkoutHdl *httpHandler.CheckoutHandler,
	localeHdl *httpHandler.LocaleHandler,
	wishlistHdl *httpHandler.WishlistHandler,
	voucherHdl *httpHandler.VoucherHandler,
	notifHdl *httpHandler.NotificationHandler,
	chatHdl *httpHandler.ChatHandler,
	currencyHdl *httpHandler.CurrencyHandler,
	webhookHdl *httpHandler.WebhookHandler,
	uploadHdl *httpHandler.UploadHandler,
	taxConfigHdl *httpHandler.AdminTaxHandler,
	broadcastHdl *httpHandler.BroadcastHandler,
	broadcastTemplateHdl *httpHandler.BroadcastTemplateHandler,
	refundHdl *httpHandler.RefundHandler,
	storeSettingsHdl *httpHandler.StoreSettingsHandler,
	reportHdl *httpHandler.ReportHandler,
	logisticWorkflowHdl *httpHandler.LogisticWorkflowHandler,
	newsletterHdl *httpHandler.NewsletterHandler,
	supportHdl *httpHandler.SupportHandler,
	affiliateHdl *httpHandler.AffiliateHandler,
	rdb *redis.Client,
	mgo *mongo.Client,
	db *sql.DB,
) http.Handler {
	r := chi.NewRouter()

	// MED-10: Remove StripSlashes to enforce strict path matching (e.g., /orders/ vs /orders)
	// r.Use(chimiddleware.StripSlashes)

	// Swagger Documentation (Root level) — hanya tersedia di non-production
	// MED-18: Strict comparison to prevent accidental exposure
	if cfg.AppEnv != "" && !strings.EqualFold(cfg.AppEnv, "production") && !strings.EqualFold(cfg.AppEnv, "prod") {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL(fmt.Sprintf("http://localhost:%s/swagger/doc.json", cfg.AppPort)),
		))
	}

	// ---------------------------------------------------------
	// MIDDLEWARES
	// ---------------------------------------------------------
	authMiddleware := middleware.Auth(rdb, cfg.JWTSecret)
	optionalAuth := middleware.OptionalAuth(rdb, cfg.JWTSecret)
	
	// Create individual middlewares
	roleAdmin := middleware.RoleMiddleware("admin")
	roleStaff := middleware.RoleMiddleware("admin", "staff")
	ipAllow := middleware.IPAllowlist(cfg.AdminIPAllowlist)

	// Combine them natively using closure function wrapping
	adminAudit := middleware.AdminAudit(mgo, "zaza_logs")
	adminMiddleware := func(next http.Handler) http.Handler {
		return ipAllow(roleAdmin(adminAudit(next)))
	}
	staffMiddleware := func(next http.Handler) http.Handler {
		return ipAllow(roleStaff(adminAudit(next)))
	}

	globalRateLimit := middleware.RateLimit(rdb)
	strictRateLimit := middleware.StrictRateLimit(rdb)
	// -----------------------------------------
	// Main Router
	// -----------------------------------------
	r.Route("/api", func(r chi.Router) {
		// API v1 Group
		r.Route("/v1", func(r chi.Router) {
			// CRIT-03: Global rate limit is already applied at the outermost middleware layer (L300).
			// Do NOT apply it again here — double application halves effective throughput.

			// Module Routes
			authHdl.RegisterRoutes(r, authMiddleware, adminMiddleware, strictRateLimit)
			prodHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			r.Get("/catalog/categories", prodHdl.GetCategories)
			cartHdl.RegisterRoutes(r, optionalAuth)
			bannerHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			playerHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			chatHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			localeHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			voucherHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
			uploadHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)

			// New Domain Routes
			r.Route("/addresses", func(r chi.Router) {
				r.Use(authMiddleware)
				addrHdl.RegisterRoutes(r)
				r.Get("/", addrHdl.GetAll)
			})

			r.Route("/orders", func(r chi.Router) {
				orderHdl.RegisterRoutes(r, authMiddleware, optionalAuth)
			})
			refundHdl.RegisterCustomerRoutes(r, authMiddleware)

			r.Route("/logistics", func(r chi.Router) {
				r.Use(optionalAuth)
				logisticsHdl.RegisterRoutes(r)
			})

			r.Route("/checkout", func(r chi.Router) {
				r.Use(optionalAuth)
				checkoutHdl.RegisterRoutes(r)
			})

			r.Get("/taxes", taxConfigHdl.GetActive)
			r.Get("/track/{order_number}", orderHdl.TrackOrder)

			r.Route("/payments", func(r chi.Router) {
				paymentHdl.RegisterRoutes(r)
			})

			r.Route("/newsletter", func(r chi.Router) {
				r.Post("/subscribe", newsletterHdl.Subscribe)
				r.Get("/verify", newsletterHdl.Verify)
			})

			supportHdl.RegisterRoutes(r, optionalAuth, func(next http.Handler) http.Handler {
				return authMiddleware(staffMiddleware(next))
			})

			r.Route("/currency", func(r chi.Router) {
				currencyHdl.RegisterRoutes(r)
			})

			// Reviews — Public
			r.Get("/products/{id}/reviews", reviewHdl.GetProductReviews)

			// Reviews — via email review token (dari link di email konfirmasi pengiriman)
			r.Group(func(r chi.Router) {
				r.Use(newMiddleware.ReviewToken(cfg.JWTSecret))
				r.Post("/reviews", reviewHdl.CreateReview)
			})

			// Reviews — via JWT biasa (dari product page saat user login)
			r.Route("/me", func(r chi.Router) {
				r.Use(authMiddleware)
				r.Post("/reviews", reviewHdl.CreateReviewAuth)
				r.Get("/reviews", reviewHdl.GetMyReviews)
				r.Delete("/reviews/{id}", reviewHdl.DeleteMyReview)
			})


			r.Route("/affiliate", func(r chi.Router) {
				r.Use(authMiddleware)
				r.Post("/register", affiliateHdl.Register)
				r.Post("/accept-terms", affiliateHdl.AcceptTerms)
				r.Get("/dashboard", affiliateHdl.GetDashboard)
				r.Get("/analytics", affiliateHdl.GetAnalytics)
				r.Get("/referrals", affiliateHdl.GetReferrals)
				r.Get("/payouts", affiliateHdl.GetPayouts)
				r.Post("/payouts", affiliateHdl.RequestPayout)
				r.Put("/settings", affiliateHdl.UpdateSettings)
				r.Post("/use-balance", affiliateHdl.UseBalanceForShopping)
			})

			// Admin / Staff Operational Routes
			r.Route("/admin", func(r chi.Router) {
				r.Use(authMiddleware)
				r.Use(staffMiddleware)

				broadcastHdl.RegisterRoutes(r)
				broadcastTemplateHdl.RegisterRoutes(r)

				r.Get("/stats", orderHdl.GetDashboardStats)

				r.Route("/orders", func(r chi.Router) {
					r.Get("/", orderHdl.GetAllOrdersAdmin)
					r.Patch("/bulk-status", orderHdl.BulkUpdateOrderStatusAdmin)
					r.Patch("/{id}/status", orderHdl.UpdateOrderStatusAdmin)
					r.Get("/{id}/history", orderHdl.GetOrderHistoryAdmin)
					r.Post("/{id}/allocate-biteship", orderHdl.AllocateBiteshipOrderAdmin)
					r.Get("/{id}/shipping-label", orderHdl.DownloadShippingLabelAdmin)
					r.Get("/bulk-shipping-labels", orderHdl.DownloadBulkShippingLabelsAdmin)
				})

				r.Route("/refunds", func(r chi.Router) {
					refundHdl.RegisterAdminRoutes(r, adminMiddleware)
				})

				r.Route("/payments", func(r chi.Router) {
					r.Post("/{id}/refund", paymentHdl.RefundOrderAdmin)
				})


 
				r.Route("/categories", func(r chi.Router) {
					r.Post("/", prodHdl.CreateCategory)
					r.Put("/{id}", prodHdl.UpdateCategory)
					r.Delete("/{id}", prodHdl.DeleteCategory)
				})

				r.Route("/products", func(r chi.Router) {
					r.Get("/", prodHdl.GetAdminProducts)
					r.Post("/", prodHdl.CreateProduct)
					r.Put("/{id}", prodHdl.UpdateProduct)
					r.Patch("/{id}/status", prodHdl.ToggleProductStatus)
					r.Patch("/{id}/adjust-stock", prodHdl.AdjustStock)
				})

				r.Route("/reviews", func(r chi.Router) {
					r.Get("/", reviewHdl.GetAllReviews)
					r.Post("/{id}/reply", reviewHdl.ReplyReview)
					r.Delete("/{id}", reviewHdl.DeleteReviewAdmin)
				})

				r.Route("/taxes", func(r chi.Router) {
					taxConfigHdl.RegisterRoutes(r)
				})

				r.Route("/settings", func(r chi.Router) {
					storeSettingsHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
				})

				r.Route("/reports", func(r chi.Router) {
					reportHdl.RegisterRoutes(r, authMiddleware, adminMiddleware)
				})

				r.Route("/affiliates", func(r chi.Router) {
					r.Get("/", affiliateHdl.AdminGetAllAffiliates)
					r.Get("/payouts", affiliateHdl.AdminGetAllPayouts)
					r.Patch("/payouts/{id}/status", affiliateHdl.AdminUpdatePayoutStatus)
				})
			})

			// Staff Logistic Workflow Routes
			r.Route("/staff", func(r chi.Router) {
				r.Use(authMiddleware)
				r.Use(staffMiddleware)

				// Admin — Verify & Lock, Picking List
				r.Post("/orders/{id}/verify-and-lock", logisticWorkflowHdl.VerifyAndLock)
				r.Post("/orders/bulk-verify-and-lock", logisticWorkflowHdl.BulkVerifyAndLock)
				r.Post("/orders/{id}/accept-task", logisticWorkflowHdl.AcceptTask)
				r.Get("/orders/{id}/picking-list", logisticWorkflowHdl.GetPickingList)
				r.Get("/orders/{id}/picking-list/pdf", logisticWorkflowHdl.DownloadPickingListPDF)
				r.Get("/orders/bulk-picking-list/pdf", logisticWorkflowHdl.DownloadBulkPickingListPDF)

				// Shared — Evidence
				r.Post("/orders/{id}/evidence/presigned-url", logisticWorkflowHdl.GeneratePresignedURL)
				r.Post("/orders/{id}/evidence", logisticWorkflowHdl.SaveEvidence)
				r.Get("/orders/{id}/evidence", logisticWorkflowHdl.GetEvidences)

				// Staff listing for assignment dropdown
				r.Get("/users/staff-list", logisticWorkflowHdl.ListStaff)

				// Gudang — Picking
				r.Route("/gudang", func(r chi.Router) {
					r.Get("/orders", logisticWorkflowHdl.GetGudangOrders)
					r.Patch("/orders/{id}/items/{itemId}/pick", logisticWorkflowHdl.PickItem)
					r.Post("/orders/{id}/handover", logisticWorkflowHdl.HandoverToPacking)
				})

				// Packing
				r.Route("/packing", func(r chi.Router) {
					r.Get("/orders", logisticWorkflowHdl.GetPackingOrders)
					r.Post("/orders/{id}/complete", logisticWorkflowHdl.CompletePacking)
				})

				// Delivery
				r.Route("/delivery", func(r chi.Router) {
					r.Get("/orders", logisticWorkflowHdl.GetDeliveryOrders)
					r.Post("/orders/{id}/dispatch", logisticWorkflowHdl.DispatchOrder)
				})

				r.Post("/heartbeat", logisticWorkflowHdl.Heartbeat)
			})

			// Enterprise Modules
			r.Route("/wishlist", func(r chi.Router) {
				r.Use(authMiddleware)
				wishlistHdl.RegisterRoutes(r)
			})

			r.Route("/notifications", func(r chi.Router) {
				r.Use(authMiddleware)
				notifHdl.RegisterRoutes(r)
			})
		})

		// API v2 Group (Reserved for future rollout)
		r.Route("/v2", func(r chi.Router) {
			// v2 targets...
		})
	})

	// Webhook Routes (MED-02: Apply rate limit)
	// MED-11: Single canonical path only — duplicate routes removed to reduce attack surface.
	r.Group(func(r chi.Router) {
		r.Use(globalRateLimit)
		r.Post("/webhooks/resend", webhookHdl.HandleResend)
		r.Post("/webhooks/biteship", webhookHdl.HandleBiteship)
	})

	// WebSocket: Notification push channel (top-level, no /api/v1 prefix)
	// Frontend connects to ws://localhost:8081/ws/notifications?token=<jwt>
	r.Get("/ws/notifications", notifHdl.ServeNotifWS)

	// Health & Ready
	healthCheckHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		dbErr := db.PingContext(r.Context())
		redisErr := rdb.Ping(r.Context()).Err()
		mongoErr := mgo.Ping(r.Context(), nil)

		status := "ok"
		if dbErr != nil || redisErr != nil || mongoErr != nil {
			status = "degraded"
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}

		// Di production, jangan bocorkan env/version ke publik
		if cfg.AppEnv == "production" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status": status,
			})
		} else {
			errs := make(map[string]string)
			if dbErr != nil { errs["postgres"] = dbErr.Error() }
			if redisErr != nil { errs["redis"] = redisErr.Error() }
			if mongoErr != nil { errs["mongo"] = mongoErr.Error() }

			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": status == "ok",
				"status":  status,
				"version": cfg.AppVersion,
				"env":     cfg.AppEnv,
				"errors":  errs,
			})
		}
	}

	// Mount health endpoints
	r.Get("/health", healthCheckHandler)
	r.Get("/api/v1/health", healthCheckHandler)

	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"status":  "ready",
		})
	})

	// MED-22: Prometheus Metrics endpoint
	// MED-10: Protected behind auth + admin to prevent info leakage.
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Handle("/metrics", promhttp.Handler())
	})

	// ---------------------------------------------------------
	// GLOBAL MIDDLEWARE STACK (applied last = outermost)
	// ---------------------------------------------------------
	var h http.Handler = r

	// Innermost layers
	h = middleware.MaxBodySize(1 << 20)(h) // 1MB limit
	h = middleware.CORS(h)
	
	// MED-21: SecurityHeaders wraps CORS (runs BEFORE CORS in request flow)
	h = middleware.SecurityHeaders(cfg.AppEnv == "production")(h)
	
	h = middleware.Logger(mgo)(h)
	h = middleware.RateLimit(rdb)(h)
	h = middleware.Timeout(h)
	
	// MED-22: Metrics wraps app logic but is inside Recovery/RequestID
	h = middleware.Metrics(h)
	
	h = chimiddleware.RequestID(h)
	h = middleware.Recovery(mgo)(h) // Absolute outermost
	
	// Phase 4: OpenTelemetry Tracing (Outermost wrapper)
	h = otelhttp.NewHandler(h, cfg.OtelServiceID)

	return h
}
