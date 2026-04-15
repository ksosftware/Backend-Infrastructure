package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"backend-template/internal/config"
	"backend-template/internal/database"
	"backend-template/internal/middleware"
	"backend-template/internal/modules/auth"
	"backend-template/internal/modules/cart"
	"backend-template/internal/modules/category"
	"backend-template/internal/modules/order"
	"backend-template/internal/modules/payment"
	"backend-template/internal/modules/product"
	"backend-template/internal/modules/user"
	"backend-template/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("Config yüklenemedi: " + err.Error())
	}

	logger.Init(cfg.App.Env)
	defer logger.Sync()

	db, err := database.ConnectPostgres(&cfg.Database)
	if err != nil {
		logger.Fatal("PostgreSQL bağlantı hatası", "error", err)
	}

	if err := database.AutoMigrate(db,
		&user.User{},
		&user.Address{},
		&auth.RefreshToken{},
		&category.Category{},
		&product.Product{},
		&product.ProductVariant{},
		&cart.Cart{},
		&cart.CartItem{},
		&order.Order{},
		&order.OrderItem{},
		&payment.Payment{},
	); err != nil {
		logger.Fatal("Migration hatası", "error", err)
	}

	_, err = database.ConnectRedis(&cfg.Redis)
	if err != nil {
		logger.Warn("Redis bağlantı hatası, Redis olmadan devam ediliyor", "error", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      cfg.App.Name,
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Use(middleware.NewRateLimiter(&cfg.Rate))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": cfg.App.Name,
		})
	})

	api := app.Group("/api/v1")

	authMw := middleware.NewAuthMiddleware(&cfg.JWT)
	protectedMw := authMw.Protected()
	adminMw := authMw.AdminOnly()

	// Repositories
	userRepo := user.NewRepository(db)
	authRepo := auth.NewRepository(db)
	categoryRepo := category.NewRepository(db)
	productRepo := product.NewRepository(db)
	cartRepo := cart.NewRepository(db)
	orderRepo := order.NewRepository(db)
	paymentRepo := payment.NewRepository(db)

	// Services
	userSvc := user.NewService(userRepo)
	authSvc := auth.NewService(authRepo, userRepo, &cfg.JWT)
	categorySvc := category.NewService(categoryRepo)
	productSvc := product.NewService(productRepo)
	cartSvc := cart.NewService(cartRepo, productRepo)
	orderSvc := order.NewService(orderRepo, cartSvc, productRepo)
	paymentSvc := payment.NewService(paymentRepo, orderSvc, &cfg.PayTR)

	// Controllers
	authCtrl := auth.NewController(authSvc)
	userCtrl := user.NewController(userSvc)
	categoryCtrl := category.NewController(categorySvc)
	productCtrl := product.NewController(productSvc)
	cartCtrl := cart.NewController(cartSvc)
	orderCtrl := order.NewController(orderSvc)
	paymentCtrl := payment.NewController(paymentSvc)

	// Routes
	auth.RegisterRoutes(api, authCtrl)
	user.RegisterRoutes(api, userCtrl, protectedMw, adminMw)
	category.RegisterRoutes(api, categoryCtrl, protectedMw, adminMw)
	product.RegisterRoutes(api, productCtrl, protectedMw, adminMw)
	cart.RegisterRoutes(api, cartCtrl, protectedMw)
	order.RegisterRoutes(api, orderCtrl, protectedMw, adminMw)
	payment.RegisterRoutes(api, paymentCtrl, protectedMw)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		logger.Info("Sunucu başlatılıyor", "port", cfg.App.Port)
		if err := app.Listen(addr); err != nil {
			logger.Fatal("Sunucu başlatılamadı", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Sunucu kapatılıyor...")
	if err := app.Shutdown(); err != nil {
		logger.Error("Sunucu kapatma hatası", "error", err)
	}
}
