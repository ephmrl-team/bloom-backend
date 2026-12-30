package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"

	authapp "github.com/ephmrl-team/bloom-backend/internal/app/auth"
	blockapp "github.com/ephmrl-team/bloom-backend/internal/app/block"
	chatapp "github.com/ephmrl-team/bloom-backend/internal/app/chat"
	exchangeapp "github.com/ephmrl-team/bloom-backend/internal/app/exchange"
	favoriteapp "github.com/ephmrl-team/bloom-backend/internal/app/favorite"
	keysapp "github.com/ephmrl-team/bloom-backend/internal/app/keys"
	mediaapp "github.com/ephmrl-team/bloom-backend/internal/app/media"
	messageapp "github.com/ephmrl-team/bloom-backend/internal/app/message"
	presenceapp "github.com/ephmrl-team/bloom-backend/internal/app/presence"
	pushapp "github.com/ephmrl-team/bloom-backend/internal/app/push"
	reportapp "github.com/ephmrl-team/bloom-backend/internal/app/report"
	sessionapp "github.com/ephmrl-team/bloom-backend/internal/app/session"
	userapp "github.com/ephmrl-team/bloom-backend/internal/app/user"
	authservice "github.com/ephmrl-team/bloom-backend/internal/auth"
	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/activity"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/apns"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/ephmrl-team/bloom-backend/internal/redis"
	"github.com/ephmrl-team/bloom-backend/internal/repository"
	chatrepo "github.com/ephmrl-team/bloom-backend/internal/repository/chat"
	chatmuterepo "github.com/ephmrl-team/bloom-backend/internal/repository/chat_mute"
	chatpinrepo "github.com/ephmrl-team/bloom-backend/internal/repository/chat_pin"
	favoriterepo "github.com/ephmrl-team/bloom-backend/internal/repository/favorite"
	keysrepo "github.com/ephmrl-team/bloom-backend/internal/repository/keys"
	mediarepo "github.com/ephmrl-team/bloom-backend/internal/repository/media"
	messagerepo "github.com/ephmrl-team/bloom-backend/internal/repository/message"
	pushdevicerepo "github.com/ephmrl-team/bloom-backend/internal/repository/push_device"
	reportrepo "github.com/ephmrl-team/bloom-backend/internal/repository/report"
	sessionrepo "github.com/ephmrl-team/bloom-backend/internal/repository/session"
	userrepo "github.com/ephmrl-team/bloom-backend/internal/repository/user"
	userblockrepo "github.com/ephmrl-team/bloom-backend/internal/repository/user_block"
	authhandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/auth"
	chathandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/chat"
	exchangehandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/exchange"
	favoritehandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/favorite"
	keyshandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/keys"
	mediahandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/media"
	messagehandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/message"
	"github.com/ephmrl-team/bloom-backend/internal/transport/http/middleware"
	pushhandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/push"
	reporthandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/report"
	sessionhandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/session"
	userhandler "github.com/ephmrl-team/bloom-backend/internal/transport/http/user"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/handler"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.LoadConfig("configs/config.yaml")

	db := repository.InitDB(cfg)
	defer db.Close()

	rdb, err := redis.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Redis error: %v", err)
	}
	defer rdb.Close()

	if err := logger.Init("logs/app.log"); err != nil {
		panic(err)
	}

	metrics.Init()
	activityTracker := activity.NewTracker(rdb)
	defer activityTracker.Close()
	cacheClient := cache.New(rdb)
	storage := objectstorage.New(cfg)
	filesStorage := objectstorage.NewFiles(cfg)

	userRepo := userrepo.NewUserRepo(db, cacheClient)
	userBlockRepo := userblockrepo.NewUserBlockRepo(db, cacheClient)
	reportRepo := reportrepo.NewReportRepo(db)
	favoriteRepo := favoriterepo.NewFavoriteRepo(db)
	chatRepo := chatrepo.NewChatRepo(db, userRepo, cacheClient)
	chatMuteRepo := chatmuterepo.NewChatMuteRepo(db, cacheClient)
	chatPinRepo := chatpinrepo.NewChatPinRepo(db, cacheClient)
	messageRepo := messagerepo.NewMessageRepo(db, cacheClient)
	sessionRepo := sessionrepo.NewSessionRepo(db, userRepo, cacheClient)
	keysRepo := keysrepo.NewKeysRepo(db, cacheClient)
	pushDeviceRepo := pushdevicerepo.NewPushDeviceRepo(db, cacheClient)
	mediaRepo := mediarepo.NewMediaRepo(db)
	jwtSvc := authservice.NewJWTService(cfg.JWT.Secret, cfg.JWTExpireDuration())
	tokenSvc := authservice.NewTokenService(jwtSvc)

	sessionApp := sessionapp.NewSessionApp(sessionRepo, userRepo, jwtSvc, tokenSvc)
	keysApp := keysapp.NewKeysApp(keysRepo, userRepo)
	authApp := authapp.NewAuthApp(sessionApp, keysApp, userRepo, rdb, activityTracker)
	exchangeApp := exchangeapp.NewExchangeApp(sessionApp, userRepo, rdb)
	presenceApp := presenceapp.NewPresenceApp(rdb)
	blockApp := blockapp.NewBlockApp(userRepo, userBlockRepo)
	mediaApp := mediaapp.NewMediaApp(mediaRepo, filesStorage, cfg.MediaSettings())
	userApp := userapp.NewUserApp(userRepo, presenceApp, rdb, storage, cfg.AvatarSettings(), mediaApp)
	chatApp := chatapp.NewChatApp(chatRepo, messageRepo, chatMuteRepo, chatPinRepo, userBlockRepo, chatRepo, mediaApp)
	messageApp := messageapp.NewMessageApp(messageRepo, chatApp, userBlockRepo, activityTracker)
	reportApp := reportapp.NewReportApp(reportRepo, userRepo)
	favoriteApp := favoriteapp.NewFavoriteApp(favoriteRepo)

	go func() {
		ctx := context.Background()
		mediaApp.CleanupExpired(ctx)
		mediaApp.CleanupDeleting(ctx)
		ticker := time.NewTicker(cfg.MediaSettings().CleanupInterval())
		defer ticker.Stop()
		for range ticker.C {
			mediaApp.CleanupExpired(ctx)
			mediaApp.CleanupDeleting(ctx)
		}
	}()

	var pushSender *apns.Client
	var pushApp *pushapp.PushApp
	if cfg.Push.Enabled {
		pushSender, err = apns.NewClient(
			cfg.Push.KeyID,
			cfg.Push.TeamID,
			cfg.Push.KeyPath,
			cfg.Push.Topic,
			cfg.Push.Environment,
		)
		if err != nil {
			log.Fatalf("Push error: %v", err)
		}
		pushApp = pushapp.NewPushApp(pushDeviceRepo, pushSender)
	}

	hub := types.NewHub(sessionApp, chatApp, presenceApp)

	authHandler := authhandler.NewAuthHandler(authApp, hub)
	exchangeHandler := exchangehandler.NewExchangeHandler(exchangeApp)
	userHandler := userhandler.NewUserHandler(userApp, blockApp, chatApp, hub)
	chatHandler := chathandler.NewChatHandler(chatApp, userApp, messageApp, presenceApp, hub)
	var pushNotifier messagehandler.PushApp
	var pushHandler *pushhandler.PushHandler
	if pushApp != nil {
		pushNotifier = pushApp
		pushHandler = pushhandler.NewPushHandler(pushApp)
	}
	messageHandler := messagehandler.NewMessageHandler(chatApp, messageApp, hub, pushNotifier)
	sessionHandler := sessionhandler.NewSessionHandler(sessionApp, chatRepo, hub)
	keysHandler := keyshandler.NewKeysHandler(keysApp)
	reportHandler := reporthandler.NewReportHandler(reportApp)
	favoriteHandler := favoritehandler.NewFavoriteHandler(favoriteApp)
	mediaHandler := mediahandler.NewMediaHandler(mediaApp)

	fiberApp := fiber.New(fiber.Config{
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "::1", "172.16.0.0/12"},
		JSONEncoder:             json.Marshal,
		JSONDecoder:             json.Unmarshal,
	})

	fiberApp.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))
	fiberApp.Use(cors.New())
	fiberApp.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
		Next: func(c *fiber.Ctx) bool {
			return c.Get("Upgrade") != ""
		},
	}))

	if cfg.RateLimit.Enabled {
		rateLimiter := middleware.NewAdaptiveRateLimiter(cfg.RateLimitWindow())

		rateLimiter.SetLimit("auth", cfg.RateLimit.AuthRequestsPerMinute)
		rateLimiter.SetLimit("report", 5)
		rateLimiter.SetLimit("api", cfg.RateLimit.GeneralRequestsPerMinute)

		fiberApp.Use(rateLimiter.RateLimit())

		go func() {
			ticker := time.NewTicker(5 * time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				rateLimiter.Cleanup()
			}
		}()
	}

	fiberApp.Use(middleware.MetricsMiddleware())

	authMiddleware := middleware.NewAuthMiddleware(sessionApp, activityTracker)

	authGroup := fiberApp.Group("/auth")
	exchangeGroup := fiberApp.Group("/exchange")
	userGroup := fiberApp.Group("/user")
	chatGroup := fiberApp.Group("/chat")
	favoriteGroup := fiberApp.Group("/favorite")
	messageGroup := fiberApp.Group("/message")
	mediaGroup := fiberApp.Group("/media")
	sessionGroup := fiberApp.Group("/session")
	pushGroup := fiberApp.Group("/push")

	authGroup.Post("/register", authHandler.Register)
	authGroup.Get("/login/begin/:auth_lookup_id", authHandler.LoginBegin)
	authGroup.Post("/login/finish", authHandler.LoginFinish)
	authGroup.Post("/recovery-key/begin", authMiddleware.Handle(), authHandler.RecoveryKeyRotateBegin)
	authGroup.Post("/recovery-key/rotate", authMiddleware.Handle(), authHandler.RecoveryKeyRotate)

	exchangeGroup.Post("/session", exchangeHandler.StartSession)

	userGroup.Get("/me", authMiddleware.Handle(), userHandler.GetUser)
	userGroup.Post("/edit", authMiddleware.Handle(), userHandler.EditUser)
	userGroup.Post("/avatar/presign", authMiddleware.Handle(), userHandler.PresignAvatar)
	userGroup.Post("/avatar/confirm", authMiddleware.Handle(), userHandler.ConfirmAvatar)
	userGroup.Post("/avatar/delete", authMiddleware.Handle(), userHandler.DeleteAvatar)
	userGroup.Get("/wallpaper", authMiddleware.Handle(), userHandler.GetWallpaper)
	userGroup.Put("/wallpaper", authMiddleware.Handle(), userHandler.SetWallpaper)
	userGroup.Delete("/wallpaper", authMiddleware.Handle(), userHandler.DeleteWallpaper)
	userGroup.Get("/search", authMiddleware.Handle(), userHandler.SearchByUsername)
	userGroup.Get("/blocked", authMiddleware.Handle(), userHandler.GetBlockedUsers)
	userGroup.Post("/delete", authMiddleware.Handle(), userHandler.DeleteUser)
	userGroup.Post("/:id/block", authMiddleware.Handle(), userHandler.BlockUser)
	userGroup.Post("/:id/unblock", authMiddleware.Handle(), userHandler.UnblockUser)
	userGroup.Get("/username/:username", userHandler.GetUserByUsername)
	userGroup.Get("/:id", userHandler.GetUserByID)
	userGroup.Get("/keys/:type", authMiddleware.Handle(), keysHandler.GetUserKeys)

	fiberApp.Post("/report", authMiddleware.Handle(), reportHandler.Create)
	favoriteGroup.Post("/create", authMiddleware.Handle(), favoriteHandler.Create)
	fiberApp.Get("/favorites", authMiddleware.Handle(), favoriteHandler.List)
	favoriteGroup.Post("/:id/delete", authMiddleware.Handle(), favoriteHandler.Delete)
	chatGroup.Post("/create", authMiddleware.Handle(), chatHandler.CreateChat)
	chatGroup.Get("/:id", authMiddleware.Handle(), chatHandler.GetChatByID)
	chatGroup.Get("/:id/presence", authMiddleware.Handle(), chatHandler.GetChatPresence)
	chatGroup.Get("/:id/read", authMiddleware.Handle(), chatHandler.GetChatLastReadMessage)
	chatGroup.Get("/:c_id/messages/after/:m_id", authMiddleware.Handle(), chatHandler.GetChatMessagesAfter)
	chatGroup.Get("/:c_id/messages/before/:m_id", authMiddleware.Handle(), chatHandler.GetChatMessagesBefore)
	chatGroup.Get("/:c_id/deleted", authMiddleware.Handle(), chatHandler.GetMessageDeletions)
	chatGroup.Get("/:c_id/messages/:m_id/thread/before/:before_id", authMiddleware.Handle(), chatHandler.GetThreadMessagesBefore)
	chatGroup.Get("/:c_id/messages/:m_id/thread/after/:after_id", authMiddleware.Handle(), chatHandler.GetThreadMessagesAfter)
	chatGroup.Post("/:id/mute", authMiddleware.Handle(), chatHandler.MuteChat)
	chatGroup.Post("/:id/unmute", authMiddleware.Handle(), chatHandler.UnmuteChat)
	chatGroup.Post("/:id/pin", authMiddleware.Handle(), chatHandler.PinChat)
	chatGroup.Post("/:id/unpin", authMiddleware.Handle(), chatHandler.UnpinChat)
	chatGroup.Put("/:id/wallpaper", authMiddleware.Handle(), chatHandler.SetWallpaper)
	chatGroup.Delete("/:id/wallpaper", authMiddleware.Handle(), chatHandler.DeleteWallpaper)
	chatGroup.Post("/:id/delete", authMiddleware.Handle(), chatHandler.DeleteChat)

	fiberApp.Get("/chats", authMiddleware.Handle(), chatHandler.GetChatsByUserID)

	messageGroup.Get("/:id", authMiddleware.Handle(), messageHandler.GetMessageByID)
	messageGroup.Post("/send", authMiddleware.Handle(), messageHandler.Send)
	messageGroup.Post("/seen", authMiddleware.Handle(), messageHandler.Seen)
	messageGroup.Post("/:id/delete", authMiddleware.Handle(), messageHandler.DeleteMessage)

	mediaGroup.Post("/presign", authMiddleware.Handle(), mediaHandler.Presign)
	mediaGroup.Post("/confirm", authMiddleware.Handle(), mediaHandler.Confirm)
	mediaGroup.Get("/quota", authMiddleware.Handle(), mediaHandler.Quota)
	mediaGroup.Get("/files", authMiddleware.Handle(), mediaHandler.ListFiles)
	mediaGroup.Delete("/files/:id", authMiddleware.Handle(), mediaHandler.DeleteFile)

	if pushHandler != nil {
		pushGroup.Post("/register", authMiddleware.Handle(), pushHandler.Register)
		pushGroup.Post("/unregister", authMiddleware.Handle(), pushHandler.Unregister)
	}

	sessionGroup.Get("/", authMiddleware.Handle(), sessionHandler.GetSessionByToken)
	sessionGroup.Post("/:id/delete", authMiddleware.Handle(), sessionHandler.DeleteSession)

	fiberApp.Get("/sessions", authMiddleware.Handle(), sessionHandler.GetUserSessions)

	fiberApp.Get("/metrics", middleware.TokenProtection(cfg.Metrics.PrometheusSecret), adaptor.HTTPHandler(promhttp.Handler()))

	fiberApp.Get("/ws", websocket.New(handler.HandleWS(hub, activityTracker)))
	fiberApp.Get("/exchange/ws", websocket.New(exchangehandler.HandleExchangeWS(hub, exchangeApp)))

	log.Fatal(fiberApp.Listen(fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)))
}
